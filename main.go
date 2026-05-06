// How would you use interfaces to achieve polymorphism?
// What’s the difference between pointer and value receivers in this context?
// How would you extend the system for new shapes without modifying existing code?

//1. By using a function which calls method in interface. So any one which satisfy the interface prints.

//2. There is no difference physically seen here but this happens in memory
// Pointer is said to be fast and the original copy that can be modified
// favlue reciever  copies the struct and its read only

//3.  Create new shape type + implement Area() method.

package main

import "fmt"

type Shape interface {
	Area() float64
}

type rectangle struct {
	len   float64
	width float64
}

type circle struct {
	raduis float64
}

// value receiver
// area of a rectangle
func (r rectangle) Area() float64 {
	area := r.len * r.width
	return area

}

// Pointer reciever
func (c *circle) Area() float64 {
	pi := 3.14
	area := pi * c.raduis * c.raduis
	return area
}

// using polymorphism
func PrintArea(s Shape) {
	fmt.Printf("%.2f\n", s.Area())
}

func main() {

	rect := rectangle{len: 5, width: 15}
	circ := &circle{raduis: 4}

	shapes := []Shape{rect, circ}

	for _, s := range shapes {
		PrintArea(s)
	}

}
