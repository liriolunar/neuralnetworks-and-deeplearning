package god

import "iter"

func Zip[T, U any](a []T, b []U) iter.Seq2[T, U] {
	return func(yield func(T, U) bool) {
		minLen := len(a)
		if len(b) < minLen {
			minLen = len(b)
		}

		for i := 0; i < minLen; i++ {
			if !yield(a[i], b[i]) {
				return
			}
		}
	}
}
