package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Invented puzzle to show the structure (not a real AoC puzzle):
// each line is a list of integers separated by spaces.
// Part 1: sum every number in the input.
// Part 2: sum the largest number of each line.

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func parseInts(line string) []int {
	var nums []int
	for _, field := range strings.Fields(line) {
		n, err := strconv.Atoi(field)
		if err != nil {
			panic(fmt.Sprintf("bad number %q in line %q", field, line))
		}
		nums = append(nums, n)
	}
	return nums
}

func part1(lines []string) int {
	total := 0
	for _, line := range lines {
		for _, n := range parseInts(line) {
			total += n
		}
	}
	return total
}

func part2(lines []string) int {
	total := 0
	for _, line := range lines {
		nums := parseInts(line)
		if len(nums) == 0 {
			continue
		}
		total += maxOf(nums)
	}
	return total
}

// maxOf returns the largest value of a non-empty slice
func maxOf(nums []int) int {
	m := nums[0]
	for _, n := range nums[1:] {
		if n > m {
			m = n
		}
	}
	return m
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	lines, err := readLines(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}
