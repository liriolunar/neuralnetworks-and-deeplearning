package god

import "iter"

func Zip[T, U any](a []T, b []U) iter.Seq2[T, U] {
	return func(yield func(T, U) bool) {
		for i := 0; i < min(len(a), len(b)); i++ {
			if !yield(a[i], b[i]) {
				return
			}
		}
	}
}
