package main

import (
	"fmt"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/data"
	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	nn := nn.NewNetwork([]int{5, 2, 3})

	for i := range nn.Biases {
		vec := god.Dot(nn.Biases[i], nn.Weights[i])
		fmt.Println(vec)
	}
}
