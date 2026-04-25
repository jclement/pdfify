package converter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeBottomCenter_DateOnly(t *testing.T) {
	got := computeBottomCenter("/nonexistent/path.md", "2026-04-25")
	if got != "2026-04-25" {
		t.Errorf("expected just the date, got %q", got)
	}
}

func TestComputeBottomCenter_NoneSuppresses(t *testing.T) {
	if got := computeBottomCenter("/nonexistent/path.md", "none"); got != "" {
		t.Errorf("expected empty for explicit none, got %q", got)
	}
	if got := computeBottomCenter("/nonexistent/path.md", "false"); got != "" {
		t.Errorf("expected empty for explicit false, got %q", got)
	}
}

func TestComputeBottomCenter_FallsBackToModDate(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(tmp, []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}
	got := computeBottomCenter(tmp, "")
	if got == "" {
		t.Fatal("expected non-empty bottom-center from mod-date fallback")
	}
	if len(got) < 10 || got[4] != '-' || got[7] != '-' {
		t.Errorf("expected YYYY-MM-DD prefix, got %q", got)
	}
}

func TestGitInfo_UntrackedFileReturnsEmpty(t *testing.T) {
	// Create a file inside the repo's tmp/ dir (gitignored) so it's
	// inside a git work tree but explicitly not tracked.
	dir := filepath.Join("..", "..", "tmp")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, "pdfify-untracked-test.md")
	if err := os.WriteFile(tmp, []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(tmp) })

	if got := gitInfo(tmp); got != "" {
		t.Errorf("expected empty gitInfo for untracked file in repo, got %q", got)
	}
}

func TestGitInfo_OutsideRepoReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, "outside.md")
	if err := os.WriteFile(tmp, []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := gitInfo(tmp); got != "" {
		t.Errorf("expected empty gitInfo outside any repo, got %q", got)
	}
}

func TestGitInfo_TrackedFileReturnsHash(t *testing.T) {
	// README.md is tracked in this repo. We expect at least a short hash.
	got := gitInfo(filepath.Join("..", "..", "README.md"))
	if got == "" {
		t.Skip("git not available or repo metadata missing — skipping")
	}
	// Strip optional " (dirty)" suffix.
	hash := strings.TrimSuffix(got, " (dirty)")
	if len(hash) < 4 {
		t.Errorf("expected short hash >= 4 chars, got %q", hash)
	}
}
