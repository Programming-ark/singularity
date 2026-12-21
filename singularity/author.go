package singularity

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Author holds the effective Git user settings for a managed repository.
type Author struct {
	Name, Email string
}

func (r *Reflections) Author() (Author, error) {
	dir := filepath.Join(filepath.Dir(r.path), "repo")
	values, err := optionalGitConfig(dir, "--null", "--get-regexp", `^user\.(name|email)$`)
	if err != nil {
		return Author{}, err
	}
	// Git emits key, newline, value and NUL in configuration order. The
	// last value for each key wins, including a local override of a global.
	var author Author
	for entry := range strings.SplitSeq(values, "\x00") {
		key, value, _ := strings.Cut(entry, "\n")
		switch key {
		case "user.name":
			author.Name = strings.TrimSpace(value)
		case "user.email":
			author.Email = strings.TrimSpace(value)
		}
	}
	return author, nil
}

// SetAuthor writes only supplied fields. Never copy an inherited value into
// local configuration just because the other field was missing.
func (r *Reflections) SetAuthor(author Author) error {
	dir := filepath.Join(filepath.Dir(r.path), "repo")
	settings := []struct{ key, value string }{
		{"user.name", author.Name},
		{"user.email", author.Email},
	}
	for _, setting := range settings {
		if setting.value != "" && (strings.TrimSpace(setting.value) == "" || strings.ContainsAny(setting.value, "\x00\r\n<>")) {
			return fmt.Errorf("invalid %s: enter a single value without angle brackets", setting.key)
		}
	}
	for _, setting := range settings {
		if setting.value == "" {
			continue
		}
		if _, err := remoteGit(dir, "--git-dir=.git", "config", "--local", "--replace-all", setting.key, strings.TrimSpace(setting.value)); err != nil {
			return fmt.Errorf("save workspace %s: %w", setting.key, err)
		}
	}
	return nil
}
