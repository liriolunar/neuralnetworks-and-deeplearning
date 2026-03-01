package main

import (
	nn "github.com/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	network := nn.GenerateRandomNetwork(10, 20)
	network.ToString()
}
