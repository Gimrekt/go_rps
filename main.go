package main

import (
	"fmt"
	rng "rps/rng"
)

func main() {
	var x string
	fmt.Println("Choose 'Rock', 'Paper', or 'Scissor',:")
	fmt.Scan(&x)
	i := rng.Rng()

	switch {
	case x == "Rock" && i == "Scissor":
		fmt.Println("player wins")
	case x == "Rock" && i == "Paper":
		fmt.Println("opponent wins")
	case x == "Rock" && i == "Rock":
		fmt.Println("tie")
	case x == "Paper" && i == "Rock":
		fmt.Println("player wins")
	case x == "Paper" && i == "Scissor":
		fmt.Println("opponent wins")
	case x == "Paper" && i == "Paper":
		fmt.Println("tie")
	case x == "Scissor" && i == "Paper":
		fmt.Println("player wins")
	case x == "Scissor" && i == "Rock":
		fmt.Println("opponent wins")
	case x == "Scissor" && i == "Scissor":
		fmt.Println("tie")
	}
}
