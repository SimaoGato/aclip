package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/huh"
	"github.com/simaogato/aclip/internal/gitutil"
	"github.com/simaogato/aclip/internal/redact"
	"github.com/simaogato/aclip/internal/tokens"
)

func main() {
	homeDir, _ := os.UserHomeDir()
	templateDir := filepath.Join(homeDir, ".ai-templates")
	redactMap := redact.Load(filepath.Join(homeDir, ".acopy_redact"))

	files, err := os.ReadDir(templateDir)
	if err != nil || len(files) == 0 {
		fmt.Println("⚠️  No templates found. Create some in ~/.ai-templates/")
		os.Exit(1)
	}

	var options []huh.Option[string]
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".txt") {
			name := strings.TrimSuffix(f.Name(), ".txt")
			options = append(options, huh.NewOption(name, f.Name()))
		}
	}

	var selectedTemplate string
	var roughDetails string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select AI Template").
				Options(options...).
				Value(&selectedTemplate),

			huh.NewText().
				Title("Rough Details").
				Description("What are we building/doing?").
				CharLimit(15000).
				Value(&roughDetails),
		),
	)

	err = form.Run()
	if err != nil {
		fmt.Println("Cancelled.")
		os.Exit(0)
	}

	templateBytes, _ := os.ReadFile(filepath.Join(templateDir, selectedTemplate))
	var finalOutput strings.Builder
	finalOutput.WriteString(string(templateBytes))
	finalOutput.WriteString("\n\n### Rough Details:\n")
	finalOutput.WriteString(roughDetails)
	finalOutput.WriteString("\n\n")

	// Read from standard input (stdin) if data is being piped in
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		pipedBytes, err := os.ReadFile(os.Stdin.Name())
		if err == nil && len(pipedBytes) > 0 {
			finalOutput.WriteString("### Piped Context:\n```text\n")
			finalOutput.WriteString(redact.Apply(string(pipedBytes), redactMap))
			finalOutput.WriteString("\n```\n\n")
		}
	}

	fileCount := 0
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
		fileCount++
	}

	finalStr := finalOutput.String()
	tokCount := tokens.Estimate(finalStr)

	if err := clipboard.WriteAll(finalStr); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to copy: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ %s prompt compiled with %d files and copied to clipboard (~%d tokens).\n", selectedTemplate, fileCount, tokCount)
}
