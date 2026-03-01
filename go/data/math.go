package god

/*
TODO: Function to multiply a vector (v) of size n by a matrix (m) of size m*n
*/
func Dot(vec []float64, matrix [][]float64) []float64 {
	arr := make([]float64, len(vec))

	for i := range matrix {
		var sum float64 = 0

		for j := 0; j < len(vec); j++ {
			/*
				m * v
				v -> 3 x 1 e m -> 3 x 3
				[
					[ 1 2 3 ]
					[ 4 5 6 ]
					[ 7 8 9 ]
				] * [1 2 3]

				[
					[ 1 * 1 + 2 * 2 + 3 * 3 ]
					[ 4 * 1 + 5 * 2 + 6 * 3 ]
					[ 7 * 1 + 8 * 2 + 9 * 3 ]
				] -> 3 x 1

				=

				[
					[ 14 ]
					[ 26 ]
					[ 50 ]
				]
			*/
		}

	}

	return arr
}
