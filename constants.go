package main

import "fmt"

// const can be also declared here outside the function
// doesnt allow shorthand declaration outside function
func main() {
	const name = "sakshi"
	fmt.Println(name)

	// multiple constants
	const (
		port = 5000
		host = "localhost"
		get  = "result"
		set  = 10
	)

	fmt.Println((port), (host), (get), (set))

}
