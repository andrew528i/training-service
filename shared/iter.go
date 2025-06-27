package shared

func Map[E any, T any](s []E, f func(E) T) []T {
	result := make([]T, len(s))

	for i := range s {
		result[i] = f(s[i])
	}

	return result
}
