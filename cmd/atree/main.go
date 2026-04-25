package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/simaogato/aclip/internal/redact"
	"github.com/simaogato/aclip/internal/tokens"
)

const maxFiles = 5000

// Node represents a directory tree node
type Node struct {
	Name     string
	IsDir    bool
	Children []*Node
}

// getGitFiles returns a list of files tracked by git, including untracked files that respect .gitignore
func getGitFiles() ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-c", "-o", "--exclude-standard")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}
	return lines, nil
}

// getFallbackFiles walks the directory tree, excluding common noisy directories
func getFallbackFiles() ([]string, error) {
	var files []string
	excludeDirs := map[string]bool{
		".git":         true,
		"node_modules": true,
		"vendor":       true,
	}

	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip excluded directories
		if d.IsDir() && excludeDirs[d.Name()] {
			return filepath.SkipDir
		}

		// Skip the root directory itself
		if path == "." {
			return nil
		}

		// Add all non-excluded files
		if !d.IsDir() {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// buildTree constructs a tree structure from a flat list of file paths
func buildTree(files []string) *Node {
	root := &Node{Name: ".", IsDir: true, Children: []*Node{}}

	for _, file := range files {
		parts := strings.Split(filepath.ToSlash(file), "/")
		current := root

		for i, part := range parts {
			isDir := i < len(parts)-1

			// Find or create child node
			var child *Node
			for _, c := range current.Children {
				if c.Name == part {
					child = c
					break
				}
			}

			if child == nil {
				child = &Node{Name: part, IsDir: isDir, Children: []*Node{}}
				current.Children = append(current.Children, child)
			}

			current = child
		}
	}

	// Sort children at each level
	sortTree(root)
	return root
}

// sortTree recursively sorts children (directories first, then alphabetically)
func sortTree(node *Node) {
	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsDir != node.Children[j].IsDir {
			return node.Children[i].IsDir
		}
		return node.Children[i].Name < node.Children[j].Name
	})

	for _, child := range node.Children {
		if child.IsDir {
			sortTree(child)
		}
	}
}

// renderTree generates ASCII tree representation
func renderTree(node *Node, prefix string, isLast bool, sb *strings.Builder) {
	if node.Name != "." {
		// Determine the branch character
		branch := "├── "
		if isLast {
			branch = "└── "
		}

		sb.WriteString(prefix)
		sb.WriteString(branch)
		sb.WriteString(node.Name)
		if node.IsDir {
			sb.WriteString("/")
		}
		sb.WriteString("\n")
	}

	// Render children
	for i, child := range node.Children {
		childIsLast := i == len(node.Children)-1
		
		// Calculate new prefix
		var newPrefix string
		if node.Name == "." {
			newPrefix = ""
		} else {
			if isLast {
				newPrefix = prefix + "    "
			} else {
				newPrefix = prefix + "│   "
			}
		}

		renderTree(child, newPrefix, childIsLast, sb)
	}
}

func main() {
	// Try git ls-files first
	files, err := getGitFiles()
	if err != nil {
		// Fallback to WalkDir
		files, err = getFallbackFiles()
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to read directory: %v\n", err)
			os.Exit(1)
		}
	}

	// Safety check
	if len(files) > maxFiles {
		fmt.Fprintf(os.Stderr, "❌ Too many files (%d). Limit is %d to prevent token overflow.\n", len(files), maxFiles)
		os.Exit(1)
	}

	// Build and render tree
	tree := buildTree(files)
	var sb strings.Builder
	sb.WriteString(".\n")
	for i, child := range tree.Children {
		isLast := i == len(tree.Children)-1
		renderTree(child, "", isLast, &sb)
	}

	treeOutput := sb.String()

	// Apply redaction
	homeDir, _ := os.UserHomeDir()
	redactMap := redact.Load(filepath.Join(homeDir, ".acopy_redact"))
	treeOutput = redact.Apply(treeOutput, redactMap)

	// Wrap in markdown
	finalOutput := "```text\n" + treeOutput + "```\n"

	// Check if output is being piped
	stat, _ := os.Stdout.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		fmt.Print(finalOutput)
		return
	}

	// Copy to clipboard
	tokCount := tokens.Estimate(finalOutput)
	if err := clipboard.WriteAll(finalOutput); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to copy: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Project tree copied to clipboard (~%d tokens).\n", tokCount)
}
