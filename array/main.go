package main

import (
	"fmt"
)


func main(){
// 	var numbers [6]int

// 	numbers[0]=1
// 	numbers[5]= 6

// fmt.Println("Array length is: ", len(numbers))
// 	fmt.Println(numbers)

	// for i := 0; i < len(numbers); i ++{
	// 	fmt.Println(numbers[i])
	// }

	numbers := [6]int{ 10, 20, 30, 40, 50, 60}


	fmt.Println(numbers)

	// slice := numbers[1:4]  
	// slice := numbers[3:]
	// slice := numbers[:3]
	slice := numbers[:]
	fmt.Println(slice)



}
