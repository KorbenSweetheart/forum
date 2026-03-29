package utils

func Ptr[T any](v T) *T {
	return &v
}

func Deref[T any](p *T, defaultValue T) T {
	if p == nil {
		return defaultValue
	}
	return *p
}
