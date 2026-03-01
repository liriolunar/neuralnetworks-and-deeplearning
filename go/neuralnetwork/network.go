package nn

import (
	"fmt"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/data"
)

type Network struct {
	Layers          uint64
	Biases, Weights [][]float64
}

func NewNetwork(sizes []uint64) *Network {
	size := uint64(len(sizes))

	layers := size
	biases := make([][]float64, size-1)
	weights := make([][]float64, size-1)

	for i, v := range sizes[1:] {
		biases[i] = god.NewRandF64Slice(v)
	}

	for m, n := range god.Zip(sizes[:len(sizes)-1], sizes[1:]) {
		weights = append(weights, god.NewRandF642dSlice(m, n)...)
	}

	return &Network{
		Layers:  layers,
		Biases:  biases,
		Weights: weights,
	}
}

func (n *Network) ToString() {
	fmt.Println(n.Layers)
	for i := range n.Layers - 1 {
		fmt.Println(n.Biases[i])
		fmt.Println(n.Weights[i])
	}
}
