package main

import (
	"fmt"
	"math/big"
	"slices"
)

// для n цифр даже сумма из одних девяток должна достигать 10^(n-1)
// с n = 10 отношение верхней оценки к этому порогу строго убывает
func allArmstrong() []string {
	var numbers []string
	lower := big.NewInt(1)
	for n := 1; ; n++ {
		var powers [10]big.Int
		for d := range powers {
			powers[d].Exp(big.NewInt(int64(d)), big.NewInt(int64(n)), nil)
		}
		var maximum big.Int
		maximum.Mul(&powers[9], big.NewInt(int64(n)))
		if maximum.Cmp(lower) < 0 {
			return numbers
		}

		upper := new(big.Int).Mul(lower, big.NewInt(10))
		upper.Sub(upper, big.NewInt(1))
		numbers = append(numbers, findByLength(n, &powers, lower, upper)...)
		lower.Mul(lower, big.NewInt(10))
	}
}

func findByLength(n int, powers *[10]big.Int, lower, upper *big.Int) []string {
	var numbers []string
	var counts [10]int
	var search func(int, int, *big.Int)
	search = func(d, left int, sum *big.Int) {
		// старшие по значению цифры уже выбраны, а оставшиеся дают от нуля до left·dⁿ
		var high big.Int
		high.Mul(&powers[d], big.NewInt(int64(left)))
		high.Add(&high, sum)
		if high.Cmp(lower) < 0 || sum.Cmp(upper) > 0 {
			return
		}
		low := sum
		if low.Cmp(lower) < 0 {
			low = lower
		}
		if high.Cmp(upper) > 0 {
			high.Set(upper)
		}

		var a, b [64]byte
		lo, hi := low.Append(a[:0], 10), high.Append(b[:0], 10)
		if !prefixFits(lo, hi, counts, d, left) {
			return
		}
		// когда сумма определена, проверка префикса охватила все n цифр
		if d == 0 || left == 0 {
			numbers = append(numbers, string(lo))
			return
		}

		var next big.Int
		next.Set(sum)
		for k := 0; k <= left; k++ {
			counts[d] = k
			search(d-1, left-k, &next)
			next.Add(&next, &powers[d])
		}
	}
	search(9, n, new(big.Int))
	// при одинаковой длине лексикографический порядок совпадает с числовым
	slices.Sort(numbers)
	return numbers
}

// общий префикс границ есть у каждого возможного результата
// для выбранных цифр известны точные количества, у остальных общий запас
func prefixFits(lo, hi []byte, counts [10]int, d, left int) bool {

	free := left
	for i, c := range lo {
		if c != hi[i] {
			break
		}
		digit := int(c - '0')
		if digit > d {
			counts[digit]--
			if counts[digit] < 0 {
				return false
			}
		} else {
			free--
			if free < 0 {
				return false
			}
		}
	}
	return true
}

func main() {
	numbers := allArmstrong()
	end := 0
	for end < len(numbers) && (len(numbers[end]) < 7 || numbers[end] == "1000000") {
		end++
	}
	fmt.Println("От 1 до 1 000 000", numbers[:end])
	fmt.Printf("Количество %d, максимум %s\n", end, numbers[end-1])
	fmt.Println("Все положительные числа Армстронга")
	for _, s := range numbers {
		fmt.Println(s)
	}
	fmt.Printf("Количество %d, максимум %s\n", len(numbers), numbers[len(numbers)-1])
}
