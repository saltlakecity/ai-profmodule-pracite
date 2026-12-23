package main

import (
	"fmt"
	"math"
	"os"
)

type observation struct {
	actual, a, b float64
}

var data = []observation{
	{72, 70, 74}, {65, 68, 63}, {81, 79, 83}, {90, 88, 91},
	{58, 60, 55}, {76, 74, 78}, {84, 82, 86}, {69, 71, 67},
}

func (o observation) predict(w float64) float64 {
	return o.b + w*(o.a-o.b)
}

type metrics struct{ mse, rmse, mae float64 }

func evaluate(rows []observation, w float64) metrics {
	var squared, absolute float64
	for _, o := range rows {
		err := o.predict(w) - o.actual
		squared += err * err
		absolute += math.Abs(err)
	}
	n := float64(len(rows))
	mse := squared / n
	return metrics{mse, math.Sqrt(mse), absolute / n}
}

func optimalWeight(rows []observation) float64 {
	// после подстановки wB = 1 − w производная пропорциональна Σ d·(w·d − r)
	var dr, dd float64
	for _, o := range rows {
		d, r := o.a-o.b, o.actual-o.b
		dr += d * r
		dd += d * d
	}
	// при одинаковых прогнозах любая пара допустимых весов даёт ту же ошибку
	if dd == 0 {
		return 0.5
	}
	return min(1, max(0, dr/dd))
}

func gradientDescent(rows []observation) (float64, int, error) {
	// для данных задачи кривизна MSE равна 34,75, поэтому шаг меньше 2/34,75 обеспечивает сходимость
	const rate = 0.02
	const tolerance = 1e-13
	w := 0.5
	for iteration := 1; iteration <= 10000; iteration++ {
		// градиент считаем по текущим ошибкам, независимо от аналитического решения
		var gradient float64
		for _, o := range rows {
			gradient += 2 * (o.predict(w) - o.actual) * (o.a - o.b)
		}
		gradient /= float64(len(rows))
		// на границе допустимого отрезка вес может перестать меняться при ненулевом градиенте
		next := min(1, max(0, w-rate*gradient))
		if math.Abs(next-w) < tolerance {
			return next, iteration, nil
		}
		w = next
	}
	return w, 10000, fmt.Errorf("градиентный спуск не сошёлся за 10000 итераций")
}

func main() {
	w := optimalWeight(data)
	gd, iterations, err := gradientDescent(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Аналитически       wA = %.12f   wB = %.12f\n", w, 1-w)
	fmt.Printf("Градиентный спуск  wA = %.12f   wB = %.12f\n", gd, 1-gd)
	fmt.Printf("Итераций %d, расхождение весов %.3g\n", iterations, math.Abs(gd-w))
	fmt.Println("№   Цена    Прогноз")
	for i, o := range data {
		fmt.Printf("%d   %.0f      %.8f\n", i+1, o.actual, o.predict(w))
	}
	fmt.Printf("%-14s %12s %12s %12s\n", "Модель", "MSE", "RMSE", "MAE")
	for _, model := range []struct {
		name   string
		weight float64
	}{
		{"A", 1}, {"B", 0}, {"Ансамбль", w}, {"Спуск", gd},
	} {
		m := evaluate(data, model.weight)
		fmt.Printf("%-14s %12.9f %12.9f %12.9f\n", model.name, m.mse, m.rmse, m.mae)
	}
}
