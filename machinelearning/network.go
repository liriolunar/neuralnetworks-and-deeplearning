package machinelearning

import "math"

type SigmoidNeuron struct {
	inputs  []float64
	weights []float64
	bias    float64
}

func (n *SigmoidNeuron) Activate() float64 {
	sum := 0.0
	for i := range n.inputs {
		sum += (n.inputs[i] * n.weights[i]) - n.bias
	}

	return 1 / (1 + math.Exp(-sum))
}
