package main

import (
	"fmt"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/pkg/data"
	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/pkg/neuralnetwork"
)

func main() {
	nn := nn.NewNetwork([]int{784, 4, 10})

	fmt.Println(nn.String())

	fmt.Println("depois do feed forward")
	a := nn.FeedForward(god.NewRandF64Slice(784))
	fmt.Println(a)
}
