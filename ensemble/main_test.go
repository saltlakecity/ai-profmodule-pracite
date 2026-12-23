package main

import (
	"math"
	"testing"
)

func TestWeights(t *testing.T) {
	for _, tc := range []struct {
		rows []observation
		want float64
	}{
		{data, 68.0 / 139},
		{[]observation{{0, 2, 1}}, 0},
		{[]observation{{3, 2, 1}}, 1},
		{[]observation{{3, 2, 2}}, 0.5},
	} {
		gd, _, err := gradientDescent(tc.rows)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []float64{optimalWeight(tc.rows), gd} {
			if !(math.Abs(w-tc.want) < 1e-12) {
				t.Errorf("вес %g, ожидалось %g", w, tc.want)
			}
		}
	}
}

func TestMetrics(t *testing.T) {
	for _, tc := range []struct{ w, mse, mae float64 }{
		{1, 4.625, 2.125}, {0, 4.25, 2}, {68.0 / 139, 102.0 / 1112, 234.0 / 1112},
	} {
		m := evaluate(data, tc.w)
		if !(math.Abs(m.mse-tc.mse) < 1e-12 && math.Abs(m.rmse-math.Sqrt(tc.mse)) < 1e-12 && math.Abs(m.mae-tc.mae) < 1e-12) {
			t.Errorf("при весе %g получено %+v", tc.w, m)
		}
	}
}
