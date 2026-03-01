package god

import "fmt"

/*
TODO: Function to multiply a vector of size n by a matrix of size m*n
*/
func Dot(b []float64, w [][]float64) {
	for i := range b {
		row := make([]float64, len(b)*len(w[i]))
		fmt.Println(row)
	}
}
