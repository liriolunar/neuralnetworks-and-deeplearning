package main

import (
	"fmt"

	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	nn := nn.NewNetwork([]int{1, 2, 3})
	a := nn.FeedForward([]float64{1})
	fmt.Println(a)
}
