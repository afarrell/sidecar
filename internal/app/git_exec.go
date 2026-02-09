package app

import (
	"path/filepath"
	"strings"

	"github.com/marcus/sidecar/internal/remote"
)

// GetWorktreesWithExec returns all worktrees using the given executor.
func GetWorktreesWithExec(exec remote.Executor, workDir string) []WorktreeInfo {
	// First, verify this is a git repo
	cmd := exec.CommandInDir(workDir, "git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return nil
	}

	// Get list of worktrees
	cmd = exec.CommandInDir(workDir, "git", "worktree", "list", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	return parseWorktreeList(string(output))
}

// GetRepoNameWithExec returns the git repository name using the given executor.
func GetRepoNameWithExec(exec remote.Executor, workDir string) string {
	// Check if this is a git repo
	cmd := exec.CommandInDir(workDir, "git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return ""
	}

	// Try to get remote URL
	cmd = exec.CommandInDir(workDir, "git", "remote", "get-url", "origin")
	output, err := cmd.Output()
	if err == nil {
		url := strings.TrimSpace(string(output))
		if name := parseRepoNameFromURL(url); name != "" {
			return name
		}
	}

	// Fallback to directory name (use basename for remote paths too)
	return filepath.Base(workDir)
}

// WorktreeExistsWithExec checks if a worktree path exists using the given executor.
// For remote executors, uses `test -d` instead of os.Stat.
func WorktreeExistsWithExec(exec remote.Executor, worktreePath string) bool {
	if exec.IsRemote() {
		// On remote: check directory exists and has .git
		cmd := exec.Command("test", "-d", worktreePath, "-a", "-e", filepath.Join(worktreePath, ".git"))
		return cmd.Run() == nil
	}
	// Local: use the existing os.Stat-based check
	return WorktreeExists(worktreePath)
}
