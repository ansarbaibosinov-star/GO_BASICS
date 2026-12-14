package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	A float64
	B float64
	C float64
}

func (t Triangle) Area() float64 {
	if t.A <= 0 || t.B <= 0 || t.C <= 0 {
		return 0

	}

	if t.A+t.B <= t.C || t.A+t.C <= t.B || t.B+t.C <= t.A {
		return 0

	}

	p := (t.A + t.B + t.C) / 2

	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C

}

func RunShapes() {

	shapes := []Shape{
		Rectangle{Width: 5, Height: 3},
		Circle{Radius: 4},

		Square{Side: 4},
		Triangle{A: 3, B: 4, C: 5},
	}

	for _, shape := range shapes {
		fmt.Println("")
		fmt.Printf("Shape: %T\n", shape)
		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())
		fmt.Println("")

	}
}
