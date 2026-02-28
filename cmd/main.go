package main

import (
	nn "github.com/neuralnetworks-and-deeplearning/machine_learning"
)

func main() {
	neurons := nn.GenerateRandomNetwork(10, 10)

	for i := range neurons.Neurons {
		neurons.Neurons[i].ToString()
	}
}
