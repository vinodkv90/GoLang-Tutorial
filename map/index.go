package main

import (
	"fmt"
)

func main() {
	student := make(map[string]int)
	student["A"] = 36
	student["Vinod"] = 36
	student["Sruthy"] = 30
	student["David"] = 8
	delete(student, "A")
	fmt.Println(student)
	for k, v := range student {
		fmt.Println("name:", k, "age:", v)
	}
}
