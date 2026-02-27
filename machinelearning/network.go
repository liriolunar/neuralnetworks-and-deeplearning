package machinelearning

import "math"

type Perceptron struct {
	inputs  []float64
	weights []float64
	bias    float64
}

func NewPerceptron(i, w []float64, b float64) *Perceptron {
	return &Perceptron{inputs: i, weights: w, bias: b}
}

func (p *Perceptron) Activate() float64 {
	sum := 0.0
	for i := range p.inputs {
		sum += (p.inputs[i] * p.weights[i]) - p.bias
	}

	return 1 / (1 + math.Exp(-sum))
}
