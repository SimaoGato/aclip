package tokens

// Estimate provides a rough estimate of LLM tokens based on standard character limits (1 token ~= 4 chars).
func Estimate(text string) int {
	return len(text) / 4
}
