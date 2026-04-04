//multiple condition switch

package main

import (
	"fmt"
	"time"
)

func main() {
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("its weekend")

	default:
		fmt.Println("its workday")

	}
}
