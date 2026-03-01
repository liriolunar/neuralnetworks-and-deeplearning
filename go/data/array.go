package god

import "iter"

func Zip[M, N any](m []M, n []N) iter.Seq2[M, N] {
	return func(yield func(M, N) bool) {
		for i := 0; i < min(len(m), len(n)); i++ {
			if !yield(m[i], n[i]) {
				return
			}
		}
	}
}
