package main

import (
	"reflect"
	"testing"
)

func TestDecimalCycles(t *testing.T) {
	want := [][]int{{1}, {153}, {370}, {371}, {407}, {136, 244}, {919, 1459}, {55, 250, 133}, {160, 217, 352}}
	if got := cycles(10); !reflect.DeepEqual(got, want) {
		t.Fatalf("циклы %v", got)
	}
}

func TestCyclesAcrossBases(t *testing.T) {
	for base := 2; base <= 16; base++ {
		// после limit переходов любая траектория в конечном множестве уже попала в цикл
		limit := cycleBound(base)
		members := make(map[int]bool)
		for _, cycle := range cycles(base) {
			for i, x := range cycle {
				if members[x] || cubeSum(x, base) != cycle[(i+1)%len(cycle)] {
					t.Fatalf("основание %d, цикл %v", base, cycle)
				}
				members[x] = true
			}
		}
		for x := 1; x <= limit; x++ {
			y := x
			for i := 0; i < limit && !members[y]; i++ {
				y = cubeSum(y, base)
			}
			if !members[y] {
				t.Fatalf("основание %d, пропущен цикл из %d", base, x)
			}
		}
	}
}
