package main

import (
	"fmt"

	"package-level-acess/counter"

	"github.com/fatih/color"
)

func main() {
	sum := counter.Increment(10, 20)
	fmt.Println(sum)

	// Print with default helper functions
	color.Cyan("Prints text in cyan.")

	// A newline will be appended automatically
	color.Blue("Prints %s in blue.", "text")

	// These are using the default foreground colors
	color.Red("We have red")
	color.Magenta("And many others ..")

}
