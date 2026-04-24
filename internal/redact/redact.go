package redact

import (
	"os"
	"strings"
)

// Load reads the ~/.acopy_redact file and returns a map of replacements
func Load(filepath string) map[string]string {
	redactions := make(map[string]string)

	data, err := os.ReadFile(filepath)
	if err != nil {
		return redactions // Return empty map if file doesn't exist
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		parts := strings.Split(line, ",")
		if len(parts) == 2 {
			redactions[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return redactions
}

// Apply takes a string and applies the redaction map
func Apply(content string, redactions map[string]string) string {
	for oldStr, newStr := range redactions {
		content = strings.ReplaceAll(content, oldStr, newStr)
	}
	return content
}
