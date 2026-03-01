package god

/*
Function to multiply a vector (v) of size n by a matrix (m) of size m*n
*/
func Dot(vec []float64, matrix [][]float64) []float64 {
	arr := make([]float64, len(vec))
	for i := range vec {
		var sum float64 = 0
		for j := range matrix[i] {
			sum += matrix[i][j] * vec[j]
		}
		arr[i] = sum
	}
	return arr
}
