package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

func main() {
	// nn := nn.NewNetwork([]int{784, 4, 10})

	// fmt.Println(nn.String())

	// fmt.Println("depois do feed forward")
	// a := nn.FeedForward(god.NewRandF64Slice(784))
	// fmt.Println(a)

	words := strings.Fields("testing randomized array in golang")

	rand.Shuffle(len(words), func(i, j int) {
		words[i], words[j] = words[j], words[i]
	})
	fmt.Println(words)

}
