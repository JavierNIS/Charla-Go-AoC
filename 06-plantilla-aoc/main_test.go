package main

import "testing"

// The example from the statement is your first test: if it fails, do not submit
func TestExample(t *testing.T) {
	lines, err := readLines("example.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := part1(lines), 49; got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
	if got, want := part2(lines), 25; got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
