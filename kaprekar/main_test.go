package main

import "testing"

func TestStep(t *testing.T) {
	for x, want := range map[int]int{3524: 3087, 3087: 8352, 8352: 6174, 6174: 6174, 1000: 999, 999: 8991, 1111: 0, 0: 0} {
		if got := step(x); got != want {
			t.Errorf("%04d → %04d, ожидалось %04d", x, got, want)
		}
	}
}

func TestDistribution(t *testing.T) {
	var got [8]int
	for x := 1000; x <= 9999; x++ {
		n := stepsToTarget(x)
		if x%1111 == 0 {
			if n != -1 {
				t.Errorf("%d достигло цели", x)
			}
			continue
		}
		if n < 0 || n >= len(got) {
			t.Fatalf("%d, шагов %d", x, n)
		}
		got[n]++
	}
	if got != [8]int{1, 356, 519, 2124, 1124, 1379, 1508, 1980} {
		t.Errorf("распределение %v", got)
	}
}
