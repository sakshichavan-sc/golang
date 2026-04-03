package main

import "fmt"

func main() {
	var name string = "golang" // in go lang when we make a variable we should use it
	fmt.Println(name)

	//when we dont mention the type of datatype the golang inders it
	var a = "golang" // type infer
	fmt.Println(a)

	var b = true
	fmt.Println(b)

	var age int = 56
	fmt.Println(age)

}
