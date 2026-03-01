package god

import "math/rand/v2"

/*
Function to generate a random float64 slice
*/
func NewRandF64Slice(size int) []float64 {
	arr := make([]float64, size)
	for i := range size {
		arr[i] = rand.Float64()
	}

	return arr
}

/*
Function to generate a random float64 2d slice
*/
func NewRandF642dSlice(m, n int) [][]float64 {
	rows := make([][]float64, m)
	data := make([]float64, m*n)

	for i := range m {
		rows[i] = data[i*n : (i+1)*n]
	}

	for i := range data {
		data[i] = rand.Float64()
	}

	return rows
}
