package main

import (
	"fmt"
	"os"
	"strconv"
)

// Sum adds every argument that parses as an integer and reports the ones that do not
func Sum(args []string) (int, []string) {
	total := 0
	var invalid []string
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			invalid = append(invalid, a)
			continue
		}
		total += n
	}
	return total, invalid
}

func main() {
	total, invalid := Sum(os.Args[1:])
	fmt.Printf("sum: %d\n", total)
	if len(invalid) > 0 {
		// Try changing %v to %d and run "go vet ./..." to see it complain
		fmt.Printf("ignored: %v\n", invalid)
	}
}
