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
