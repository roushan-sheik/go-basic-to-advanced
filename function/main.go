package main

import "fmt"

func main() {
	// annonymusFunction
	printName := func() {
		fmt.Println("Roushan sheik")
	}

	printName()

	// iife function
	func(name string) {
		fmt.Println("my name is ", name)
	}("Roushan sheik from iffe")

}
