package singularity

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Analyze uses committed paths only. A new workspace, when requested, is
// staged outside the original worktree and starts from its current branch.
func Analyze(destination string) (string, error) {
	root, err := remoteGit(".", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	branch, err := remoteGit(root, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("select a local branch first: %w", err)
	}
	files, err := remoteGit(root, "ls-tree", "-rz", "--name-only", "HEAD")
	if err != nil {
		return "", err
	}
	counts := map[string]int{}
	for name := range strings.SplitSeq(files, "\x00") {
		if name == "" {
			continue
		}
		dir, _, ok := strings.Cut(name, "/")
		if !ok {
			dir = ""
		}
		counts[dir]++
	}
	policy := RepositoryPolicy{RootBranch: branch, Domains: map[string]DomainPolicy{}}
	policy.CrossDomain.Strategy = "handoff"
	var report strings.Builder
	fmt.Fprintf(&report, "Committed files on %s\n", branch)
	sanitize := regexp.MustCompile("[^a-zA-Z0-9_-]+")
	for _, dir := range slices.Sorted(maps.Keys(counts)) {
		name := strings.Trim(sanitize.ReplaceAllString(dir, "-"), "-")
		pattern := strings.NewReplacer("\\", "\\\\", "*", "\\*", "?", "\\?", "[", "\\[").Replace(dir) + "/**"
		if dir == "" {
			name = "project"
			pattern = "*"
		}
		if name == "" {
			name = "area"
		}
		for name == branch || name == ConfigBranch || policy.Domains[name].Paths != nil {
			name += "-area"
		}
		policy.Domains[name] = DomainPolicy{Paths: []string{pattern}, ConsolidationRequired: true}
		fmt.Fprintf(&report, "  %-18s %5d  %q\n", name, counts[dir], pattern)
	}
	if destination != "" {
		target, err := filepath.Abs(destination)
		if err != nil {
			return "", err
		}
		if rel, err := filepath.Rel(root, target); err == nil && filepath.IsLocal(rel) {
			return "", fmt.Errorf("choose a new directory outside the original worktree")
		}
		_, err = cloneWorkspace(root, target, func(_ string, state string) (RepositoryPolicy, error) {
			path := filepath.Join(state, "policy.yaml")
			if err := WritePolicy(path, policy); err != nil {
				return policy, err
			}
			return configPolicy(state)
		})
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&report, "Created %s with the original repository as origin. Review .singularity/policy.yaml before sharing.\n", target)
	}
	return report.String(), nil
}
