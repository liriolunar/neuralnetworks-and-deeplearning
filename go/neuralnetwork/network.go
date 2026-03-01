package nn

import (
	"fmt"

	god "github.com/neuralnetworks-and-deeplearning/math"
)

// type NeuralNetwork struct {
// 	Neurons []Perceptron
// }

// func NewNeuronNetwork(perceptrons []Perceptron) *NeuralNetwork {
// 	return &NeuralNetwork{perceptrons}
// }

// func GenerateRandomNetwork(neuronsQty, inputsQty uint64) *NeuralNetwork {
// 	neurons := make([]Perceptron, neuronsQty)
// 	for i := range neuronsQty {
// 		inputs, weights := make([]float64, inputsQty), make([]float64, inputsQty)
// 		bias := (rand.Float64() * 2) - 1
// 		for j := range inputsQty {
// 			inputs[j] = (rand.Float64() * 2) - 1
// 			weights[j] = (rand.Float64() * 2) - 1
// 		}
// 		neurons[i] = *NewPerceptron(inputs, weights, bias)
// 	}
// 	return &NeuralNetwork{Neurons: neurons}
// }

// func (nn *NeuralNetwork) FeedForward() {

// }

// func (nn *NeuralNetwork) ToString() {
// 	for i := range nn.Neurons {
// 		nn.Neurons[i].ToString()
// 	}
// }

type Network struct {
	Layers          uint64
	Biases, Weights []float64
}

func NewNetwork(sizes []uint64) *Network {
	size := uint64(len(sizes))

	// layers := size
	biases := make([][]float64, size-1)
	// weights := make([][]float64, size-1)

	for i, v := range sizes[1:] {
		biases[i] = god.NewRandF64Slice(v)
	}

	fmt.Println(biases)

	return &Network{}
}
