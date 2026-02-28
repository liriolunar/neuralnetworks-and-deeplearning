package nn

import (
	"fmt"
	"math"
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
	fmt.Printf("activated = %f\n", p.Activate())
	for i := range p.Inputs {
		fmt.Printf("(input %f -> weight %f)\n", p.Inputs[i], p.Weights[i])
	}
}
