package main

import (
	"fmt"

	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/pkg/neuralnetwork"
)

func main() {
	net := nn.NewNetwork([]int{3, 4, 2})
	fmt.Println("Network Initialized successfully.")

	fmt.Println("\n--- Testing UpdateMiniBatch directly ---")
	learningRate := 0.1

	dummyMiniBatch := []nn.Data{
		{Input: []float64{0.5, 0.8, 0.1}, Output: 1},
		{Input: []float64{0.9, 0.2, 0.3}, Output: 0},
	}

	net.UpdateMiniBatch(dummyMiniBatch, learningRate)
	fmt.Println()

	fmt.Println("\n--- Testing UpdateMiniBatch via SGD ---")

	dummyTrainingData := []nn.Data{
		{Input: []float64{0.1, 0.2, 0.3}, Output: 1},
		{Input: []float64{0.4, 0.5, 0.6}, Output: 0},
		{Input: []float64{0.7, 0.8, 0.9}, Output: 1},
		{Input: []float64{0.2, 0.4, 0.6}, Output: 0},
	}

	epochs := 2
	miniBatchSize := 2

	net.SGD(nil, dummyTrainingData, learningRate, epochs, miniBatchSize)
	fmt.Println("\nSGD test complete.")
}
