// Go provides a shorthand declaration using :=
package main

import "fmt"

func main() {
	name := "golang" //(:= used when declared and assigned the same value)
	fmt.Println(name)

	// depends on the need, here we just declared the variable with type but assigned later
	var nest string
	nest = "sakshi"
	fmt.Println(nest)

	var price float32 = 50.6 // data type mentioned
	fmt.Println(price)

	var price1 = 50.5
	fmt.Println(price1)

	price2 := 50.5
	fmt.Println(price2)

}
