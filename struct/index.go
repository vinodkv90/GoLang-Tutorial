package main

import "fmt"

func main() {

	// struct declaration
	// type student struct {
	// 	name string
	// 	age  int
	// }
	// student_1 := student{
	// 	name: "Vinod",
	// 	age:  36,
	// }
	// student_2 := student{
	// 	name: "Sruthy",
	// 	age:  30,
	// }
	// student_3 := student{
	// 	name: "David",
	// 	age:  8,
	// }

	// short hand declaration
	// student := struct {
	// 	name string
	// 	age  int
	// }{
	// 	name: "Vinod",
	// 	age:  36,
	// }

	type Score struct {
		math int
		phy  int
		chem int
	}

	type student struct {
		name  string
		age   int
		score Score
	}

	student_1 := student{
		name: "Vinod",
		age:  36,
		score: Score{
			math: 90,
			phy:  80,
			chem: 70,
		},
	}

	fmt.Println(student_1)
}
