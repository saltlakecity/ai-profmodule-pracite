package main

import (
	"fmt"
	"slices"
)

const target = 6174

func step(x int) int {
	// четыре позиции сохраняют ведущие нули даже у промежуточного числа 999
	var digits [4]int
	for i := range digits {
		digits[i] = x % 10
		x /= 10
	}
	slices.Sort(digits[:])
	// в разности abcd − dcba крайние цифры имеют коэффициент 999, средние — 90
	return 999*(digits[3]-digits[0]) + 90*(digits[2]-digits[1])
}

func stepsToTarget(x int) int {
	// повтор до встречи с целью означает, что весь дальнейший путь уже известен
	seen := make(map[int]bool)
	for steps := 0; ; steps++ {
		if x == target {
			return steps
		}
		if seen[x] {
			return -1
		}
		seen[x] = true
		x = step(x)
	}
}

func main() {
	// группируем по первому достижению цели, поэтому само число 6174 требует ноль шагов
	groups := make(map[int][]int)
	longest := 0
	for x := 1000; x <= 9999; x++ {
		steps := stepsToTarget(x)
		groups[steps] = append(groups[steps], x)
		longest = max(longest, steps)
	}
	for steps := 0; steps <= longest; steps++ {
		fmt.Printf("Шагов %d, чисел %d\n", steps, len(groups[steps]))
	}
	fmt.Println("За один шаг")
	printNumbers(groups[1])
	fmt.Printf("За максимальные %d шагов\n", longest)
	printNumbers(groups[longest])
	fmt.Println("Не достигают 6174 (исключены условием)", groups[-1])
}

func printNumbers(numbers []int) {
	for len(numbers) > 0 {
		n := min(15, len(numbers))
		fmt.Println(numbers[:n])
		numbers = numbers[n:]
	}
}
