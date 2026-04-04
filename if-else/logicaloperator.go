package main

import "fmt"

func main() {
	// var role string = "admin"
	// var haspermission = true
	// if role == "admin" || haspermission { //OR operator
	// 	fmt.Println("yes")
	// }
	var role = "admin"
	var haspermission = true
	if role == "admin" && haspermission {
		fmt.Println("yes")
	}
}
