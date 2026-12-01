package main

import (
	"fmt"
	"math"
)

// Any type with an Area() float64 method is a Shape.
// There is no "implements" keyword: interfaces are satisfied implicitly.
type Shape interface {
	Area() float64
}

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 { return r.W * r.H }

type Circle struct {
	R float64
}

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// String makes Circle satisfy fmt.Stringer, again without declaring it
func (c Circle) String() string { return fmt.Sprintf("Circle(r=%.1f)", c.R) }

func main() {
	shapes := []Shape{
		Rect{W: 3, H: 4},
		Circle{R: 1},
	}

	total := 0.0
	for _, s := range shapes {
		fmt.Printf("%v -> %.2f\n", s, s.Area())
		total += s.Area()
	}
	fmt.Printf("total area: %.2f\n", total)

	// Type switch to recover the concrete type when you need it
	for _, s := range shapes {
		switch v := s.(type) {
		case Rect:
			fmt.Println("rect with width", v.W)
		case Circle:
			fmt.Println("circle with radius", v.R)
		}
	}
}
