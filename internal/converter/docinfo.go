// docinfo.go derives auto-populated metadata for the document footer:
// the effective date (frontmatter override or file mod time) and git
// commit info when the file is tracked.
package converter

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// fileModDate returns the file's last-modified date as YYYY-MM-DD.
// Returns the empty string if the file can't be stat'd.
func fileModDate(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fi.ModTime().Format("2006-01-02")
}

// gitInfo returns short commit info for the file if it lives in a git repo
// AND is tracked. Returns "abc1234" when clean, "abc1234 (dirty)" when the
// file has uncommitted changes, or "" if not tracked / not in a repo / git
// unavailable.
func gitInfo(path string) string {
	dir := filepath.Dir(path)
	base := filepath.Base(path)

	// Tracked-file check. ls-files --error-unmatch exits non-zero for
	// untracked files and outside-repo paths.
	if err := exec.Command("git", "-C", dir, "ls-files", "--error-unmatch", "--", base).Run(); err != nil {
		return ""
	}

	out, err := exec.Command("git", "-C", dir, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return ""
	}
	hash := strings.TrimSpace(string(out))
	if hash == "" {
		return ""
	}

	statusOut, _ := exec.Command("git", "-C", dir, "status", "--porcelain", "--", base).Output()
	if strings.TrimSpace(string(statusOut)) != "" {
		return hash + " (dirty)"
	}
	return hash
}

// computeBottomCenter assembles the auto-populated bottom-center footer
// string from the effective date and git info. An explicit "none"/"false"
// date suppresses both pieces.
func computeBottomCenter(absInput, mergedDate string) string {
	if mergedDate == "none" || mergedDate == "false" {
		return ""
	}

	date := mergedDate
	if date == "" {
		date = fileModDate(absInput)
	}

	gi := gitInfo(absInput)
	switch {
	case date != "" && gi != "":
		return date + " · " + gi
	case date != "":
		return date
	default:
		return gi
	}
}
