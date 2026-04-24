package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/simaogato/cli-tools/internal/gitutil"
	"github.com/simaogato/cli-tools/internal/redact"
	"github.com/simaogato/cli-tools/internal/tokens"
)

// extractMethod uses bracket counting to pull a C-style method out of a file.
func extractMethod(filePath, targetMethod string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var result strings.Builder
	scanner := bufio.NewScanner(file)

	inMethod := false
	bracketDepth := 0
	foundBrackets := false

	// NEW: Regex to find double-quoted strings
	strRegex := regexp.MustCompile(`".*?"`)

	for scanner.Scan() {
		line := scanner.Text()

		// Look for the method signature (ignores comments loosely)
		if !inMethod && strings.Contains(line, targetMethod+"(") && !strings.HasPrefix(strings.TrimSpace(line), "//") {
			inMethod = true
		}

		if inMethod {
			result.WriteString(line + "\n")

			// NEW: Strip strings from the line so we don't count brackets inside them
			cleanLine := strRegex.ReplaceAllString(line, "")

			// Count brackets on the CLEANED line
			bracketDepth += strings.Count(cleanLine, "{")
			bracketDepth -= strings.Count(cleanLine, "}")

			if strings.Contains(cleanLine, "{") {
				foundBrackets = true
			}

			// If we've started tracking brackets and hit 0, the method is done
			if foundBrackets && bracketDepth <= 0 {
				break
			}
		}
	}

	if !inMethod {
		return "", fmt.Errorf("method '%s' not found", targetMethod)
	}

	return result.String(), nil
}

func main() {
	if len(os.Args) < 3 || len(os.Args)%2 == 0 {
		fmt.Fprintln(os.Stderr, "Usage: amethod <file> <method> [<file2> <method2> ...]")
		os.Exit(1)
	}

	homeDir, _ := os.UserHomeDir()
	redactMap := redact.Load(filepath.Join(homeDir, ".acopy_redact"))

	var finalOutput strings.Builder

	// Process pairs of arguments: [file, method]
	for i := 1; i < len(os.Args); i += 2 {
		filePath := os.Args[i]
		methodName := os.Args[i+1]

		extractedCode, err := extractMethod(filePath, methodName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Skipping '%s': %v\n", methodName, err)
			continue
		}

		// Git relative pathing & Redaction
		absPath, err := filepath.Abs(filePath)
		var displayPath string
		if err == nil {
			displayPath = gitutil.GetDisplayPath(absPath)
		} else {
			displayPath = filePath
		}
		displayPath = redact.Apply(displayPath, redactMap)

		ext := strings.TrimPrefix(filepath.Ext(filePath), ".")
		if ext == "" {
			ext = "text"
		}

		finalOutput.WriteString(fmt.Sprintf("File: %s (Method: %s)\n```%s\n", displayPath, methodName, ext))
		finalOutput.WriteString(redact.Apply(extractedCode, redactMap))
		finalOutput.WriteString("```\n\n")
	}

	finalStr := finalOutput.String()

	// If output is completely empty, exit
	if strings.TrimSpace(finalStr) == "" {
		fmt.Fprintln(os.Stderr, "❌ No methods extracted.")
		os.Exit(1)
	}

	// 🚨 THE UNIX PIPE CHECK 🚨
	// If we are being piped to another command (like aprompt), write to Stdout, NOT clipboard.
	stat, _ := os.Stdout.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		fmt.Print(finalStr)
		return
	}

	// Otherwise, act like acopy and ship to clipboard
	tokCount := tokens.Estimate(finalStr)
	if err := clipboard.WriteAll(finalStr); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to copy: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Extracted methods copied to clipboard (~%d tokens).\n", tokCount)
}
