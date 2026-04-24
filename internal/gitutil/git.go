package gitutil

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// GetDisplayPath returns 'repo_name/relative_path' if inside a git repo,
// otherwise it just returns the absolute path.
func GetDisplayPath(absPath string) string {
	cmd := exec.Command("git", "-C", filepath.Dir(absPath), "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		// Not in a git repo, return absolute path
		return absPath
	}

	gitRoot := strings.TrimSpace(string(out))
	repoName := filepath.Base(gitRoot)

	// Get the path relative to the git root
	relPath, err := filepath.Rel(gitRoot, absPath)
	if err != nil {
		return absPath
	}

	return filepath.Join(repoName, relPath)
}
