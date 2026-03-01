package god

import "math/rand/v2"

func NewRandF64Slice(size uint64) []float64 {
	arr := make([]float64, size)
	for i := range size {
		arr[i] = rand.Float64()
	}

	return arr
}
