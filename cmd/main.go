package main

import (
	"fmt"

	nn "github.com/neuralnetworks-and-deeplearning/machine_learning"
)

func main() {
	neurons := nn.GenerateRandomNetwork(30, 40)
	fmt.Println(neurons)
}
