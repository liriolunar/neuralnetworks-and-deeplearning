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

func (p *Perceptron) Z() float64 {
	sum := p.Bias
	for i := range p.Inputs {
		sum += (p.Inputs[i] * p.Weights[i])
	}
	return sum
}

func (p *Perceptron) Activate() float64 {
	z := p.Z()
	if z > 0 {
		return 1
	} else {
		return 0
	}
}

func (p *Perceptron) ActivateSigmoid() float64 {
	output := 1 / (1 + math.Exp(-p.Z()))
	return output
}

func (p *Perceptron) ToString() {
	fmt.Printf("\nbias = %f\n", p.Bias)
	fmt.Printf("activated = %f\n", p.Activate())
	fmt.Printf("sigmoid activated = %f\n", p.ActivateSigmoid())
	for i := range p.Inputs {
		fmt.Printf("(input %f -> weight %f)\n", p.Inputs[i], p.Weights[i])
	}
}
