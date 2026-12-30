package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The diff is sent to a third-party AI provider, so it must only contain
// content the user staged.
func TestGetGitDiffOnlyContainsStagedContent(t *testing.T) {
	for _, withHead := range []bool{false, true} {
		name := "without HEAD"
		if withHead {
			name = "with HEAD"
		}
		t.Run(name, func(t *testing.T) {
			outside := filepath.Join(t.TempDir(), "outside")
			write(t, outside, "SECRET_SYMLINK\n")
			t.Chdir(t.TempDir())
			git(t, "init", "-q")
			if withHead {
				write(t, "base.txt", "base\n")
				git(t, "add", ".")
				git(t, "-c", "user.name=t", "-c", "user.email=t@example.com",
					"-c", "commit.gpgsign=false", "commit", "-qm", "base")
			}

			write(t, "staged.txt", "STAGED_CONTENT\n")
			if err := os.Symlink(outside, "link"); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			git(t, "add", ".")
			write(t, "staged.txt", "STAGED_CONTENT\nSECRET_UNSTAGED\n")
			write(t, ".env", "SECRET_UNTRACKED\n")

			diff, err := GetGitDiffIgnoringMoves(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(diff, "STAGED_CONTENT") {
				t.Errorf("staged content missing from diff:\n%s", diff)
			}
			if strings.Contains(diff, "SECRET_") {
				t.Errorf("unstaged content leaked into diff:\n%s", diff)
			}
		})
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
