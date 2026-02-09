package main

import (
	"fmt"
)

type Student struct {
	Name string
	Age  int
}

func main() {
	arr := [5]int{1, 2, 3, 4, 5}
	students := [5]Student{
		{"David", 20},
		{"John", 21},
		{"Jane", 22},
		{"Mark", 23},
		{"Mary", 24},
	}

	// for i := 0; i < len(arr); i++ {
	// 	fmt.Println(arr[i])
	// }
	// for i := 0; i < len(students); i++ {
	// 	fmt.Println(students[i].Name, students[i].Age)
	// }

	for _, v := range arr {
		fmt.Println(v)
	}
	for _, i := range students {
		fmt.Println("Name:", i.Name, "Age:", i.Age)
	}
}
