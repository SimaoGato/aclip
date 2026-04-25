package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/simaogato/aclip/internal/gitutil"
	"github.com/simaogato/aclip/internal/redact"
	"github.com/simaogato/aclip/internal/tokens"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: acopy <files>")
		os.Exit(1)
	}

	homeDir, _ := os.UserHomeDir()
	redactMap := redact.Load(filepath.Join(homeDir, ".acopy_redact"))

	var finalOutput strings.Builder

	for _, file := range os.Args[1:] {
		contentBytes, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️ Skipping '%s': %v\n", file, err)
			continue
		}

		absPath, err := filepath.Abs(file)
		var displayPath string
		if err == nil {
			displayPath = gitutil.GetDisplayPath(absPath)
		} else {
			displayPath = file
		}
		displayPath = redact.Apply(displayPath, redactMap)

		ext := strings.TrimPrefix(filepath.Ext(file), ".")
		if ext == "" {
			ext = "text"
		}

		finalOutput.WriteString(fmt.Sprintf("File: %s\n```%s\n", displayPath, ext))
		finalOutput.WriteString(redact.Apply(string(contentBytes), redactMap))
		finalOutput.WriteString("\n```\n\n")
	}

	finalStr := finalOutput.String()
	tokCount := tokens.Estimate(finalStr)

	if tokCount > 32000 {
		fmt.Printf("⚠️  WARNING: Payload is massive (~%d tokens). The AI might hallucinate or reject it.\n", tokCount)
	}

	if err := clipboard.WriteAll(finalStr); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to copy to clipboard: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ %d files copied to the clipboard (~%d tokens).\n", len(os.Args)-1, tokCount)
}
