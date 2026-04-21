package tui

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func clamp(value int, size int) int {
	if value < 0 {
		return 0
	}
	if value >= size {
		return size - 1
	}
	return value
}
