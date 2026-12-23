package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func cubeSum(x, base int) int {
	sum := 0
	for x > 0 {
		d := x % base
		sum += d * d * d
		x /= base
	}
	return sum
}

// начиная с первого n, для которого base^(n-1) > n·(base-1)³,
// преобразование строго уменьшает число, поэтому максимум цикла лежит ниже порога
func cycleBound(base int) int {
	d := base - 1
	cube := d * d * d
	threshold := 1
	n := 1
	for threshold <= n*cube {
		threshold *= base
		n++
	}
	// у предшественника максимума тоже не более n-1 цифр
	return (n - 1) * cube
}

func cycles(base int) [][]int {
	limit := cycleBound(base)
	// метка старта отличает замыкание текущего пути от входа в уже изученный путь
	seen := make([]int, limit+1)
	var result [][]int
	for start := 1; start <= limit; start++ {
		if seen[start] != 0 {
			continue
		}
		x := start
		for seen[x] == 0 {
			seen[x] = start
			x = cubeSum(x, base)
		}
		if seen[x] != start {
			continue
		}
		cycle := []int{x}
		for y := cubeSum(x, base); y != x; y = cubeSum(y, base) {
			cycle = append(cycle, y)
		}
		// поворот к наименьшему элементу сохраняет направление переходов
		i := slices.Index(cycle, slices.Min(cycle))
		cycle = append(cycle[i:], cycle[:i]...)
		result = append(result, cycle)
	}
	slices.SortFunc(result, func(a, b []int) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return a[0] - b[0]
	})
	return result
}

func main() {
	for base := 2; base <= 16; base++ {
		found := cycles(base)
		fmt.Printf("Основание %d, циклов %d, максимальная длина %d\n", base, len(found), len(found[len(found)-1]))
		for _, cycle := range found {
			var path []string
			for _, x := range cycle {
				path = append(path, strconv.FormatInt(int64(x), base))
			}
			fmt.Printf("  длина %d   %s → %s\n", len(cycle), strings.Join(path, " → "), path[0])
		}
	}
}
