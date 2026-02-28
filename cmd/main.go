package main

import (
	"github.com/neuralnetworks-and-deeplearning/machinelearning"
)

func main() {
	network := machinelearning.GenerateRandomNetwork(10, 10)
	for i := range network.Neurons {
		network.Neurons[i].ToString()
	}
}
