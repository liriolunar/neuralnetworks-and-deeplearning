package machinelearning

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type Perceptron struct {
	Inputs  []float64
	Weights []float64
	Bias    float64
}

func NewPerceptron(inputs, weights []float64, bias float64) *Perceptron {
	return &Perceptron{Inputs: inputs, Weights: weights, Bias: bias}
}

func (p *Perceptron) Activate() float64 {
	sum := 0.0
	for i := range p.Inputs {
		sum += (p.Inputs[i] * p.Weights[i]) - p.Bias
	}

	return 1 / (1 + math.Exp(-sum))
}

func (p *Perceptron) ToString() {
	fmt.Printf("\nbias = %f\n", p.Bias)
	for i := range p.Inputs {
		fmt.Printf("(input %f -> weight %f)\n", p.Inputs[i], p.Weights[i])
	}
}

type NeuronNetwork struct {
	Neurons []Perceptron
}

func NewNeuronNetwork(perceptrons []Perceptron) *NeuronNetwork {
	return &NeuronNetwork{perceptrons}
}

func GenerateRandomNetwork(nNeurons, nInputs uint64) *NeuronNetwork {
	neurons := make([]Perceptron, nNeurons)

	for i := range nInputs {
		inputs, weights := make([]float64, nInputs), make([]float64, nInputs)
		bias := rand.Float64()
		for j := range nInputs {
			inputs[j], weights[j] = rand.Float64(), rand.Float64()
		}
		neurons[i] = *NewPerceptron(inputs, weights, bias)
	}
	return &NeuronNetwork{Neurons: neurons}
}
