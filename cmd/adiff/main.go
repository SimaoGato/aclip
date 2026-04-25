package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/simaogato/aclip/internal/redact"
	"github.com/simaogato/aclip/internal/tokens"
)

const helpText = `
adiff - AI-Ready Git Diff Copier

USAGE:
  adiff [git diff arguments]

DESCRIPTION:
  Wraps 'git diff', applies redactions from ~/.acopy_redact, formats
  the output as a Markdown block, and copies it to your clipboard.

THE "AI CONTEXT" CHEAT SHEET:
  adiff                         Uncommitted local changes
  adiff --staged                Staged changes (git add, but not committed)
  adiff master...HEAD           PR Review: branch vs master
  adiff main...HEAD             PR Review: branch vs main
  adiff HEAD~1 HEAD             Review your last commit
  adiff master...HEAD -- <file> PR Review for a specific file only
`

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h" || os.Args[1] == "help") {
		fmt.Println(strings.TrimPrefix(helpText, "\n"))
		os.Exit(0)
	}

	homeDir, _ := os.UserHomeDir()
	redactMap := redact.Load(filepath.Join(homeDir, ".acopy_redact"))

	args := []string{"diff"}
	if len(os.Args) > 1 {
		args = append(args, os.Args[1:]...)
	}

	cmd := exec.Command("git", args...)
	outputBytes, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "⚠️  Failed to run git diff. Are you inside a Git repository?\n")
		os.Exit(1)
	}

	diffOutput := string(outputBytes)
	if strings.TrimSpace(diffOutput) == "" {
		fmt.Fprintln(os.Stderr, "⚠️  No change found.")
		os.Exit(1)
	}

	var finalOutput strings.Builder
	finalOutput.WriteString("Git Diff:\n```diff\n")

	redactedDiff := redact.Apply(diffOutput, redactMap)
	finalOutput.WriteString(redactedDiff)

	if !strings.HasSuffix(redactedDiff, "\n") {
		finalOutput.WriteString("\n")
	}
	finalOutput.WriteString("```\n")

	finalStr := finalOutput.String()
	tokCount := tokens.Estimate(finalStr)

	if err := clipboard.WriteAll(finalStr); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to copy to clipboard: %v\n", err)
		os.Exit(1)
	}

	target := "not committed changes"
	if len(os.Args) > 1 {
		target = fmt.Sprintf("'git diff %s'", strings.Join(os.Args[1:], " "))
	}
	fmt.Printf("✅ Diff of %s copied to the clipboard (~%d tokens).\n", target, tokCount)
}
