package main

import (
	"fmt"
	"strings"
)

var name string = "David K " // name is a string variable

var age int = 8           // age is an integer variable
var number float64 = 3.14 // number is a floating-point variable
var num int = 100         // num is an integer variable

const Pi float64 = 3.14159265358979323846 // Pi is a constant

var isStudent bool = true // isStudent is a boolean variable

func main() {
	lastName := "Vinod" // lastName is a string variable
	a := 10             // a is an integer variable
	b := 20             // b is an integer variable

	x := true  // x is a boolean variable
	y := false // y is a boolean variable

	fmt.Println("Hello " + name + lastName + "!")
	fmt.Println("You are " + fmt.Sprintf("%d", age) + " years old.")
	fmt.Println("Your number is " + fmt.Sprintf("%f", number) + ".")
	fmt.Println("Your number is " + fmt.Sprintf("%d", num) + ".")
	fmt.Println("The value of Pi is " + fmt.Sprintf("%f", Pi) + ".")
	fmt.Println("Are you a student? " + fmt.Sprintf("%v", isStudent))

	fmt.Println("a + b = " + fmt.Sprintf("%d", a+b))
	fmt.Println("a - b = " + fmt.Sprintf("%d", a-b))
	fmt.Println("a * b = " + fmt.Sprintf("%d", a*b))
	fmt.Println("a / b = " + fmt.Sprintf("%f", float64(a)/float64(b)))
	fmt.Println("a % b = " + fmt.Sprintf("%d", a%b))
	fmt.Println("a == b = " + fmt.Sprintf("%v", a == b))
	fmt.Println("a != b = " + fmt.Sprintf("%v", a != b))
	fmt.Println("a < b = " + fmt.Sprintf("%v", a < b))
	fmt.Println("a > b = " + fmt.Sprintf("%v", a > b))
	fmt.Println("a <= b = " + fmt.Sprintf("%v", a <= b))
	fmt.Println("a >= b = " + fmt.Sprintf("%v", a >= b))

	fmt.Println("x && y = " + fmt.Sprintf("%v", x && y))
	fmt.Println("x || y = " + fmt.Sprintf("%v", x || y))
	fmt.Println("!x = " + fmt.Sprintf("%v", !x))
	fmt.Println("!y = " + fmt.Sprintf("%v", !y))

	fmt.Println("x = " + fmt.Sprintf("%v", x))
	fmt.Println("y = " + fmt.Sprintf("%v", y))

	fmt.Println(len(lastName))
	fmt.Println(strings.Compare(name, lastName))
	fmt.Println(strings.Contains(name, lastName))

}
