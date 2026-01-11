package main

import "fmt"

func main() {
	var newPointer = new(float32)
	fmt.Printf("%T %v %v\n", newPointer, newPointer, *newPointer)
	*newPointer = 3
	fmt.Printf("%T %v %v", newPointer, newPointer, *newPointer)

}
