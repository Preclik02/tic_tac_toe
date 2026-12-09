package main

import (

	"fmt"
	"time"

)

func random() {

	

	now := time.Now()
	seed := now.Second()

	fmt.Println(second)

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
	
	random()

}
