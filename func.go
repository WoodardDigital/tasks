package main

import (
	"fmt"
)

type Foo int

func (f Foo) A() {
	fmt.Println("A")
}
func (f Foo) B() {
	fmt.Println("B")
}
func (f Foo) C() {
	fmt.Println("C")
}

func main() {
	var f Foo
	bar := func(foo func()) {
		f.foo()
	}
	bar(A)
	bar(B)
	bar(C)
}
