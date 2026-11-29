package main

import (
	"math/rand"
	"testing"
	"fmt"
)


func BenchmarkIsConsecutiveMap(b *testing.B) {
	wrapperBenchmark(isConsecutiveMap, consecutiveInput, b)
}

func BenchmarkIsConsecutiveArray(b *testing.B) {
	wrapperBenchmark(isConsecutiveArray, consecutiveInput, b)
}

func BenchmarkIsDuplicatedMap(b *testing.B) {
	wrapperBenchmark(isConsecutiveMap, duplicatedInput, b)
}

func BenchmarkIsDuplicatedArray(b *testing.B) {
	wrapperBenchmark(isConsecutiveArray, duplicatedInput, b)
}


var sink bool

func wrapperBenchmark(funcName func([]int) bool, funcInputGenerater func(n int) []int, b *testing.B) {
	for _, n := range sizes {
		b.Run(sizeName(n), func(b *testing.B) {
			b.ReportAllocs()
			input := funcInputGenerater(n)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sink = funcName(input)
			}
		})
	}
}

func sizeName(size int) string {
	return fmt.Sprintf("n=%d", size)
}

var sizes = []int{10, 1000, 100000, 1000000}

func consecutiveInput(n int) []int {
	nums := rand.New(rand.NewSource(42)).Perm(n)
	return nums
}

func duplicatedInput(n int) []int {
	nums := consecutiveInput(n)
	nums[n-1] = nums[0]
	return nums
}
