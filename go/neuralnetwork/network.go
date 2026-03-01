package nn

import (
	"fmt"
	"math"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/data"
)

type Network struct {
	Layers  int
	Biases  [][]float64
	Weights [][][]float64
}

func NewNetwork(sizes []int) *Network {
	numLayers := len(sizes)

	layers := numLayers

	biases := make([][]float64, numLayers-1)

	for i, v := range sizes[1:] {
		biases[i] = god.NewRandF64Slice(v)
	}

	weights := make([][][]float64, numLayers-1)

	for i := 0; i < numLayers-1; i++ {
		weights[i] = god.NewRandF642dSlice(sizes[i+1], sizes[i])
	}

	return &Network{
		Layers:  layers,
		Biases:  biases,
		Weights: weights,
	}
}

func (nn *Network) String() string {
	res := fmt.Sprintf("Network with %d layers\n", nn.Layers)
	res += "==================================\n\n"

	for i := 0; i < nn.Layers-1; i++ {
		res += fmt.Sprintf("[Layer %d of %d]\n", i+2, nn.Layers)

		numBiases := len(nn.Biases[i])

		numNeurons := len(nn.Weights[i])
		numConnections := len(nn.Weights[i][0])
		totalWeights := numNeurons * numConnections

		res += fmt.Sprintf(
			"> Weights (%d total, %d neurons x %d connections):\n%v\n",
			totalWeights, numNeurons, numConnections, nn.Weights[i])
		res += fmt.Sprintf("> Biases (%d):\n%v\n", numBiases, nn.Biases[i])
		res += "\n"
	}

	return res
}

func (nn *Network) FeedForward(a []float64) []float64 {
	for i := 0; i < nn.Layers-1; i++ {
		z := god.Dot(a, nn.Weights[i])

		for j := range z {
			z[j] = sigmoid(z[j] + nn.Biases[i][j])
		}

		a = z
	}
	return a
}

func sigmoid(z float64) float64 {
	return 1.0 / (1.0 + math.Exp(-z))
}
