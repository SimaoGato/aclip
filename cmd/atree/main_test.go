package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetGitFiles(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	
	// Change to the temp directory
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)
	
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	
	// Initialize a git repo
	if err := exec.Command("git", "init").Run(); err != nil {
		t.Skip("git not available, skipping test")
	}
	
	// Configure git for the test
	exec.Command("git", "config", "user.email", "test@example.com").Run()
	exec.Command("git", "config", "user.name", "Test User").Run()
	
	// Create some test files
	testFiles := []string{
		"tracked.txt",
		"subdir/tracked2.txt",
		"untracked.txt",
	}
	
	for _, file := range testFiles {
		dir := filepath.Dir(file)
		if dir != "." {
			os.MkdirAll(dir, 0755)
		}
		os.WriteFile(file, []byte("test content"), 0644)
	}
	
	// Track some files
	exec.Command("git", "add", "tracked.txt", "subdir/tracked2.txt").Run()
	exec.Command("git", "commit", "-m", "initial commit").Run()
	
	// Create a .gitignore to test exclusion
	os.WriteFile(".gitignore", []byte("ignored.txt\n"), 0644)
	os.WriteFile("ignored.txt", []byte("should be ignored"), 0644)
	
	// Run getGitFiles
	files, err := getGitFiles()
	if err != nil {
		t.Fatalf("getGitFiles() error = %v", err)
	}
	
	// Check that tracked files are included
	if !contains(files, "tracked.txt") {
		t.Errorf("Expected tracked.txt to be in results")
	}
	
	if !contains(files, "subdir/tracked2.txt") {
		t.Errorf("Expected subdir/tracked2.txt to be in results")
	}
	
	// Check that untracked files are included
	if !contains(files, "untracked.txt") {
		t.Errorf("Expected untracked.txt to be in results (untracked files should be included)")
	}
	
	// Check that ignored files are NOT included
	if contains(files, "ignored.txt") {
		t.Errorf("Expected ignored.txt to NOT be in results (should respect .gitignore)")
	}
}

func TestGetGitFilesNotInRepo(t *testing.T) {
	// Create a temporary directory that's NOT a git repo
	tmpDir := t.TempDir()
	
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)
	
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	
	// This should return an error since we're not in a git repo
	_, err = getGitFiles()
	if err == nil {
		t.Error("Expected error when not in a git repository")
	}
}

func TestBuildTree(t *testing.T) {
	files := []string{
		"file1.txt",
		"dir1/file2.txt",
		"dir1/file3.txt",
		"dir2/subdir/file4.txt",
	}
	
	tree := buildTree(files)
	
	if tree.Name != "." {
		t.Errorf("Expected root name to be '.', got %s", tree.Name)
	}
	
	if !tree.IsDir {
		t.Error("Expected root to be a directory")
	}
	
	if len(tree.Children) != 3 {
		t.Errorf("Expected 3 children at root level, got %d", len(tree.Children))
	}
}

func TestSortTree(t *testing.T) {
	// Create a tree with unsorted children
	root := &Node{
		Name:  ".",
		IsDir: true,
		Children: []*Node{
			{Name: "zebra.txt", IsDir: false},
			{Name: "dirB", IsDir: true},
			{Name: "apple.txt", IsDir: false},
			{Name: "dirA", IsDir: true},
		},
	}
	
	sortTree(root)
	
	// Directories should come first, then alphabetically
	expected := []string{"dirA", "dirB", "apple.txt", "zebra.txt"}
	for i, child := range root.Children {
		if child.Name != expected[i] {
			t.Errorf("Expected child %d to be %s, got %s", i, expected[i], child.Name)
		}
	}
}

func TestRenderTree(t *testing.T) {
	tree := &Node{
		Name:  ".",
		IsDir: true,
		Children: []*Node{
			{
				Name:  "dir1",
				IsDir: true,
				Children: []*Node{
					{Name: "file1.txt", IsDir: false},
				},
			},
			{Name: "file2.txt", IsDir: false},
		},
	}
	
	var sb strings.Builder
	for i, child := range tree.Children {
		isLast := i == len(tree.Children)-1
		renderTree(child, "", isLast, &sb)
	}
	
	output := sb.String()
	
	// Check that output contains expected tree characters
	if !strings.Contains(output, "├──") && !strings.Contains(output, "└──") {
		t.Error("Expected tree output to contain branch characters")
	}
	
	if !strings.Contains(output, "dir1/") {
		t.Error("Expected directory to have trailing slash")
	}
	
	if !strings.Contains(output, "file1.txt") {
		t.Error("Expected file1.txt in output")
	}
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
