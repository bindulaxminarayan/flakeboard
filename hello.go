package main

import "fmt"

type TestResult struct {
	Name       string
	Passed     bool
	DurationMs int
}

func main() {

	fmt.Println("Flakeboard starting")

	// A slice of 4 results, written by hand
	results := []TestResult{
		{Name: "TestLogin", Passed: true, DurationMs: 120},
		{Name: "TestCheckout", Passed: true, DurationMs: 340},
		{Name: "TestLogin", Passed: false, DurationMs: 95},
		{Name: "TestSearch", Passed: true, DurationMs: 210},
	}

	// append adds one more (now 5 results)
	results = append(results, TestResult{Name: "TestProfile", Passed: false, DurationMs: 180})

	// Count failures per test name
	failures := map[string]int{}
	for _, r := range results {
		if !r.Passed {
			failures[r.Name]++
		}
	}

	fmt.Println("Results:", len(results))
	fmt.Println("Failures per test:", failures)
}
