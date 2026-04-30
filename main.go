package main

import "fmt"

// var name = "arif khan hoy" // correct out of func write
// name := "Hello" // incorrect out of func write
// ! new function
// func addTwoNumbers(a int, b int) {
// 	fmt.Println(a % b)
// }

func yourCountry(countryName string) string {
	myCoutry := fmt.Sprintf("%s ", countryName)
	return myCoutry
}

func main() {
	myCountry := yourCountry("BD")
	myCountry2 := yourCountry("IRL")
	fmt.Printf("My country name is %s \n", myCountry)
	fmt.Printf("Second country name is %s ", myCountry2)
	// addTwoNumbers(3, 6)
	// variable declaration
	// var name string
	// name = "Arif"
	// var name = "arif khan hoy"
	// shortcut
	// name := "Hello"
	// age := 23
	// fmt.Println(name, age)
	// var (
	// 	name    string = "Minhaj uddin arif"
	// 	age     int16  = 23
	// 	vercity string = "BGC"
	// )
	// fmt.Println(name, age, vercity)
	// var x, y, z int = 23, 10, 10
	// const PI = 3.1414
	// const age = 23
	// const name string = "Arif"
	// fmt.Println(name)
	// fmt.Println(PI, age)
	// fmt.Println(x, y, z)

	// zeros
	// var a int
	// fmt.Println(a)
	// var flowerName string
	// fmt.Println(flowerName)

	// var name string = "arif"
	// age := 23
	// var cgpa float64 = 3.400

	// // fmt.Printf("My name is %s and my age is %d and my cgpa is  %.2f ", name, age, cgpa)
	// formattedString := fmt.Sprintf("My name is %s and my age is %d and my cgpa is %.2f ", name, age, cgpa)
	// fmt.Println(formattedString)

}
