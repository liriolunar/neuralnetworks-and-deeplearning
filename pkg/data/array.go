package god

import "iter"

/*
Function to convert two arrays of any size to a pair array
*/
func Zip[M, N any](m []M, n []N) iter.Seq2[M, N] {
	return func(yield func(M, N) bool) {

		for i := 0; i < min(len(m), len(n)); i++ {

			if !yield(m[i], n[i]) {
				return
			}
		}
	}
}

// Returns de index for the greater number in the slice
func ArgMax[T ~int | float64](arr []T) int {
	if len(arr) == 1 {
		return 0
	}

	max := 0
	for i := range arr {
		if arr[i] > arr[max] {
			max = i
		}
	}

	return max
}
