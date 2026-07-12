package main

import (
	"errors"
	"fmt"
)

func main (){

	result, err := divide(5,0)

	if err != nil {
		fmt.Println(err)
		return
		
	}

	fmt.Println("Result is : ", result)

}


func divide (a int, b int)(int, error){
	if b == 0 {
		return 0, errors.New("b can not be zero")
	}
	
	return a/b, nil

}