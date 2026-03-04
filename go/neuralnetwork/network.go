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

/*
 * Stochastic Gradient Descent (SGD)
 * can be used to sped-up learning by
 * the idea is to compute a estimate
 * for cost function in a mini-batch
 * of inputs randomly chosen x_1,...,x_n
 * basically is an array of random inputs
 *
 * training_data: array of inputs
 * epochs: number of passes in the training data
 * mini_batch_size: size of the group that will estimate the cost
 * eta: learning rate
 * test_data: tuple of values with a desired output
 */
func SGD(
	test_data *[]TestData,
	training_data []float64,
	eta float64,
	epochs, mini_batch_size int,
) {

	if test_data != nil {
		panic("TODO")
	}
	panic("TODO")
}

type TestData struct {
	Input  []float64
	Output int
}

/*
 * mini_batch
 * eta
 */
func update_mini_batch(mini_batch [][]float64, eta float64) {
	panic("TODO")
}
