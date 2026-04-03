package main

import "fmt"

// for is the only construct in go for looping
// while does not exist in go
func main() {
	// framing in while loop using for
	// i := 1
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }
	// // Infinite loop using for
	// for {
	// 	println("1") // infinite looping
	// }

	// classic for loop
	// for i := 0; i <= 3; i++ {
	// 	break // stops the loop
	// 	// continue : helps skip the iteration
	// 	fmt.Println(i)
	// }

	//1.22 range
	for i := range 5 { // prints only uptil 4
		fmt.Println(i)
	}
}
