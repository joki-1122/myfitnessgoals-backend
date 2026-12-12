package converters

func ConvertToStringSlice[T interface{ String() string }](items []T) []string {
	if items == nil {
		return nil
	}
	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.String()
	}
	return result
}
