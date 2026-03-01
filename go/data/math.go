package god

/*
Function to multiply a vector (v) of size n by a matrix (m) of size m*n
*/
func Dot(a []float64, w [][]float64) []float64 {
	size := len(w)
	product := make([]float64, size)

	for i := range w {
		var sum float64 = 0

		if len(w[i]) != len(a) {
			panic("arrays with incompatible lenght")
		}

		for j := range a {
			sum += w[i][j] * a[j]
		}
		product[i] = sum
	}

	return product
}
