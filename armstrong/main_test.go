package main

import (
	"math/big"
	"slices"
	"testing"
)

func TestAllArmstrong(t *testing.T) {
	got := allArmstrong()
	want := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "153", "370", "371", "407", "1634", "8208", "9474", "54748", "92727", "93084", "548834"}
	if len(got) != 88 {
		t.Fatalf("найдено %d вместо 88", len(got))
	}
	if !slices.Equal(got[:len(want)], want) || len(got[len(want)]) < 7 || got[len(want)] == "1000000" {
		t.Fatal("неверный список до миллиона")
	}
	if got[len(got)-1] != "115132219018763992565095597973971522401" {
		t.Fatal("неверный максимум")
	}
	// пересчитываем сумму непосредственно по записи числа, без отсечения ветвей
	for i, s := range got {
		if i > 0 && (len(s) < len(got[i-1]) || len(s) == len(got[i-1]) && s <= got[i-1]) {
			t.Fatalf("нарушен порядок у %s", s)
		}
		var sum, term big.Int
		for _, c := range s {
			term.Exp(big.NewInt(int64(c-'0')), big.NewInt(int64(len(s))), nil)
			sum.Add(&sum, &term)
		}
		if sum.String() != s {
			t.Errorf("%s даёт %s", s, &sum)
		}
	}
}
