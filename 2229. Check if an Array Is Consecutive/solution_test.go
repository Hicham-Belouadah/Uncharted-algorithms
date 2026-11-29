package main

import "testing"

func TestIsConsecutiveMap(t *testing.T) {
	wrapperTest(isConsecutiveMap, t)
}

func TestIsConsecutiveArray(t *testing.T) {
	wrapperTest(isConsecutiveArray, t)
}

func wrapperTest(funcName func([]int) bool, t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		// Examples from the problem statement
		{name: "example 1: shuffled run", nums: []int{1, 3, 4, 2}, want: true},
		{name: "example 2: gap at 2", nums: []int{1, 3}, want: false},
		{name: "example 3: unsorted run", nums: []int{3, 5, 4}, want: true},

		// Smallest inputs
		{name: "single element", nums: []int{5}, want: true},
		{name: "single zero", nums: []int{0}, want: true},
		{name: "two consecutive", nums: []int{7, 6}, want: true},
		{name: "two non-consecutive", nums: []int{1, 5}, want: false},

		// Duplicates: the span check alone would wrongly pass some of these
		{name: "all equal", nums: []int{2, 2, 2}, want: false},
		{name: "duplicate with correct span", nums: []int{1, 1, 3}, want: false},
		{name: "duplicate at the end", nums: []int{1, 2, 2}, want: false},
		{name: "duplicate at the start", nums: []int{4, 4, 5}, want: false},

		// Span too large: must return false without indexing out of bounds
		{name: "huge span, small n", nums: []int{0, 100000}, want: false},
		{name: "span one too big", nums: []int{1, 2, 4}, want: false},

		// Boundary values from the constraints
		{name: "starts at zero", nums: []int{0, 1, 2}, want: true},
		{name: "max value", nums: []int{100000}, want: true},
		{name: "run at upper bound", nums: []int{99999, 100000}, want: true},
		{name: "run at upper bound, one gap", nums: []int{99998, 100000}, want: false},

		// Negative numbers (outside the constraints, but the offset logic should hold)
		{name: "negative run", nums: []int{-3, -1, -2}, want: true},
		{name: "negative with gap", nums: []int{-1, 1}, want: false},
		{name: "crosses zero", nums: []int{-1, 0, 1}, want: true},

		// Order should not matter
		{name: "descending run", nums: []int{5, 4, 3, 2, 1}, want: true},
		{name: "run starting in the middle", nums: []int{3, 1, 2}, want: true},
	}


	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := funcName(test.nums)

			if got != test.want {
				t.Errorf("%q: Failed -- want: %v -> got: %v", test.name, test.want, got)
			}
		})
	}
}
