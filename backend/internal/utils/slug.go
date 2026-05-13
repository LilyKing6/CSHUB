package utils

func GenerateSlug(title string) string {
	slug := []byte(title)
	for i := 0; i < len(slug); i++ {
		if slug[i] >= 'A' && slug[i] <= 'Z' {
			slug[i] = slug[i] + 32
		}
		if slug[i] < 'a' || slug[i] > 'z' {
			if slug[i] >= '0' && slug[i] <= '9' {
				continue
			}
			slug[i] = '-'
		}
	}
	result := string(slug)
	for i := 0; i < len(result)-1; i++ {
		if result[i] == '-' && result[i+1] == '-' {
			result = result[:i] + result[i+1:]
			i--
		}
	}
	if len(result) > 0 && result[len(result)-1] == '-' {
		result = result[:len(result)-1]
	}
	return result
}
