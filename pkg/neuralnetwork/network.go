package nn

import (
	"fmt"
	"math"
	"math/rand/v2"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/pkg/data"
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

// Stochastic Gradient Descent (SGD)
// can be used to sped-up learning by
// the idea is to compute a estimate
// for cost function in a mini-batch
// of inputs randomly chosen x_1,...,x_n
// basically is an array of random inputs
//
// training_data: array of inputs
// epochs: number of passes in the training data
// mini_batch_size: size of the group that will estimate the cost
// eta: learning rate
// test_data: tuple of values with a desired output
func (nn *Network) SGD(
	test_data *[]Data,
	training_data []Data,
	eta float64,
	epochs, mini_batch_size int,
) {
	n := len(training_data)
	for epoch := range epochs {
		rand.Shuffle(n, func(i, j int) {
			training_data[i], training_data[j] = training_data[j], training_data[i]
		})
		var mini_batches [][]Data
		for k := 0; k < n; k += mini_batch_size {
			offset := k + mini_batch_size

			if n == min(offset, n) {
				offset = n
			}

			mini_batches = append(mini_batches, training_data[k:offset])
		}

		for _, mini_batch := range mini_batches {
			nn.UpdateMiniBatch(mini_batch, eta)
		}

		if test_data != nil {
			fmt.Printf("Epoch %d %d/%d\n", epoch, nn.Evaluate(*test_data), len(*test_data))
		} else {
			fmt.Printf("Epoch %d complete\n", epoch)
		}
	}

}

func (nn *Network) UpdateMiniBatch(mini_batch []Data, eta float64) {
	/*
	* update weights and biases using SGD via backpropagation
	* to a single mini-batch -> (x,y)
	 */

	for _, batch := range mini_batch {
		fmt.Println(batch)
		// delta_nabla_w, delta_nabla_b := nn.Backprop(batch.Input, batch.Output)
	}
}

// Avaliar se a rede acertou ou não
// levando em considerção camada de ativação e resultado esperado
func (nn *Network) Evaluate(test_data []Data) int {
	correct := 0
	for _, data := range test_data {
		if god.ArgMax(nn.FeedForward(data.Input)) == data.Output {
			correct++
		}
	}
	return correct
}

func (nn *Network) Backprop(x, y float64) ([][]float64, [][][]float64) {
	nabla_b := make([][]float64, nn.Layers)
	nabla_w := make([][][]float64, nn.Layers)

	activation := x
	activations := make([][][]float64, nn.Layers)
	zs := make([][][]float64, nn.Layers)

	return nabla_b, nabla_w
}

func (nn *Network) CostDerivate(output_activations []float64, y float64) { panic("TODO") }

func sigmoid(z float64) float64 { return 1.0 / (1.0 + math.Exp(-z)) }

func sigmoid_prime(z float64) float64 { return sigmoid(z) * (1 - sigmoid(z)) }

type Data struct {
	Input  []float64
	Output int
}
