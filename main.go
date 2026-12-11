package main

import (

	"fmt"
	"time"

)

func random(size int) int{

	var number int

	now := time.Now()
	seed := now.Second()

	fmt.Println(seed)

	number = seed * 12

	if number < size {
	
	} else {
		
	}


	return number 
}

func print_grid(grid [3][3]string) {

}

func main() {

	
	var grid [3][3]string

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid); j++ {
			grid[i][j] = " . "
		}
	}
	fmt.Println(grid)
	
	random_number := random(15)
	
	fmt.Println(random_number)


}
