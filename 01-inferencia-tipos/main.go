package main

import "fmt"

func main() {
	var lives int = 3 // explicit type
	name := "gopher"  // inferred: string
	pi := 3.14159     // inferred: float64

	// Zero values: every variable starts with a usable value, never garbage
	var count int
	var label string

	// No implicit conversions. This line does not compile:
	//   var total float64 = lives
	total := float64(lives) * pi

	fmt.Printf("lives: %v (%T)\n", lives, lives)
	fmt.Printf("name:  %v (%T)\n", name, name)
	fmt.Printf("pi:    %v (%T)\n", pi, pi)
	fmt.Printf("count: %v (%T)\n", count, count)
	fmt.Printf("label: %q (%T)\n", label, label)
	fmt.Printf("total: %.2f\n", total)
}
