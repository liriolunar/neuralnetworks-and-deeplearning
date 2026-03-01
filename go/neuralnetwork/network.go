package nn

type Network struct {
	Layers          uint64
	Biases, Weights []float64
}

// func NewNetwork(sizes []uint64) *Network {
// 	size := uint64(len(sizes))

// 	layers := size
// 	biases := make([][]float64, size-1)
// 	weights := make([][]float64, size-1)

// 	for i, v := range sizes[1:] {
// 		biases[i] = god.NewRandF64Slice(v)
// 	}

// 	return &Network{}
// }
