package main

import (
	"fmt"

	nn "github.com/neuralnetworks-and-deeplearning/machine_learning"
)

func main() {
	// neuralNetwork := nn.GenerateRandomNetwork(200, 300)

	// const C = 1
	// for i := range neuralNetwork.Neurons {
	// 	fmt.Println("================= BEFORE =================")
	// 	neuralNetwork.Neurons[i].ToString()
	// 	fmt.Println("=========================================")
	// 	neuralNetwork.Neurons[i].Bias *= C
	// 	for j := range neuralNetwork.Neurons[i].Weights {
	// 		neuralNetwork.Neurons[i].Weights[j] *= C
	// 	}
	// 	fmt.Println("================= AFTER =================")
	// 	neuralNetwork.Neurons[i].ToString()
	// 	fmt.Println("=========================================")
	// }

	network := nn.NewNetwork([]float64{10.20, 20.0})
	fmt.Println(*network)
}
