package converters

func ConvertToValueObjectSlice[T ~string](items []string) []T {
	if items == nil {
		return nil
	}
	result := make([]T, len(items))
	for i, item := range items {
		result[i] = T(item)
	}
	return result
}

func ConvertToIntPointer[T ~int](value *T) *int {
	if value == nil {
		return nil
	}
	v := int(*value)
	return &v
}
