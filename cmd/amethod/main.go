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
	inMultiLineComment := false

	for scanner.Scan() {
		line := scanner.Text()

		// Look for the method signature (check if we're not in a comment)
		if !inMethod && !inMultiLineComment {
			trimmed := strings.TrimSpace(line)
			if strings.Contains(line, targetMethod+"(") && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "*") {
				inMethod = true
			}
		}

		if inMethod {
			result.WriteString(line + "\n")

			// Count brackets while respecting comments and strings
			delta := countBracketsInLine(line, &inMultiLineComment)
			bracketDepth += delta

			if delta > 0 {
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

// countBracketsInLine counts { and } brackets while ignoring those in comments and strings.
// It uses a state machine to track context (string literals, comments).
// The inMultiLineComment pointer tracks state across lines.
func countBracketsInLine(line string, inMultiLineComment *bool) int {
	count := 0
	inString := false
	inSingleQuote := false
	escapeNext := false

	for i := 0; i < len(line); i++ {
		ch := line[i]

		// Handle escape sequences in strings
		if escapeNext {
			escapeNext = false
			continue
		}

		if inString || inSingleQuote {
			// Inside a string literal
			if ch == '\\' {
				escapeNext = true
				continue
			}
			if inString && ch == '"' {
				inString = false
			} else if inSingleQuote && ch == '\'' {
				inSingleQuote = false
			}
			continue
		}

		if *inMultiLineComment {
			// Inside a multi-line comment
			if ch == '*' && i+1 < len(line) && line[i+1] == '/' {
				*inMultiLineComment = false
				i++ // Skip the '/'
			}
			continue
		}

		// Check for comment starts
		if ch == '/' && i+1 < len(line) {
			next := line[i+1]
			if next == '/' {
				// Single-line comment - ignore rest of line
				break
			}
			if next == '*' {
				// Multi-line comment start
				*inMultiLineComment = true
				i++ // Skip the '*'
				continue
			}
		}

		// Check for string literal starts
		if ch == '"' {
			inString = true
			continue
		}
		if ch == '\'' {
			inSingleQuote = true
			continue
		}

		// Count brackets outside of comments and strings
		if ch == '{' {
			count++
		} else if ch == '}' {
			count--
		}
	}

	return count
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
