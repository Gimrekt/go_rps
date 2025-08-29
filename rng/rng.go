package rps

import (
	"fmt"
	"math/rand/v2"
)

func Rng() string {
	i := []string{
		"Rock",
		"Paper",
		"Scissor",
	}
	Opponent := i[rand.IntN(len(i))]
	fmt.Println("Opponent Choose:", Opponent)
	return Opponent
}
