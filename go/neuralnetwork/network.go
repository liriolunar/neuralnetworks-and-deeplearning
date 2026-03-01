package nn

import (
	"math/rand/v2"
)

type NeuralNetwork struct {
	Neurons []Perceptron
}

func NewNeuronNetwork(perceptrons []Perceptron) *NeuralNetwork {
	return &NeuralNetwork{perceptrons}
}

func GenerateRandomNetwork(neuronsQty, inputsQty uint64) *NeuralNetwork {
	neurons := make([]Perceptron, neuronsQty)
	for i := range neuronsQty {
		inputs, weights := make([]float64, inputsQty), make([]float64, inputsQty)
		bias := (rand.Float64() * 2) - 1
		for j := range inputsQty {
			inputs[j] = (rand.Float64() * 2) - 1
			weights[j] = (rand.Float64() * 2) - 1
		}
		neurons[i] = *NewPerceptron(inputs, weights, bias)
	}
	return &NeuralNetwork{Neurons: neurons}
}

func (nn *NeuralNetwork) FeedForward() {

}

func (nn *NeuralNetwork) ToString() {
	for i := range nn.Neurons {
		nn.Neurons[i].ToString()
	}
}
