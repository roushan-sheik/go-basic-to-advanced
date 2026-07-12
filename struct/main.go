package main

import "fmt"

func main() {

	type user struct {
		name       string
		age        int
		isLoggedIn bool
		greet      func()
	}

	person1 := user{
		name:       "Rohan",
		age:        20,
		isLoggedIn: false,
	}
	person1.greet = func() {
		fmt.Println("User name is:", person1.name)
	}
	person1.greet()

}
