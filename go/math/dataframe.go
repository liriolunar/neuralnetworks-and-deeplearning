package god

import "math/rand/v2"

func NewRandF642dSlice(x, y uint64) [][]float64 {
	rows := make([][]float64, x)
	data := make([]float64, x*y)

	for i := range x {
		rows[i] = data[i*y : (i+1)*y]
	}

	for i := range x {
		data[i] = rand.Float64()
	}

	return rows
}

func NewRandF64Slice(size uint64) []float64 {
	arr := make([]float64, size)
	for i := range size {
		arr[i] = rand.Float64()
	}

	return arr
}
