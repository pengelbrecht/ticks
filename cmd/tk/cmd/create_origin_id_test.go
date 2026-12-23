package cmd

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// Every three-character id is in use on origin, none in the working tree: a new
// tick must get a longer one.
func TestCreateSkipsIDsThatOriginUses(t *testing.T) {
	repoDir, _ := setupTestRepo(t)
	setupTickConfig(t, repoDir)
	git := func(stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	blob := git("{}", "hash-object", "-w", "--stdin")
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	var issues strings.Builder
	for _, a := range chars {
		for _, b := range chars {
			for _, c := range chars {
				fmt.Fprintf(&issues, "100644 blob %s\t%c%c%c.json\n", blob, a, b, c)
			}
		}
	}
	tree := git(issues.String(), "mktree")
	tree = git(fmt.Sprintf("040000 tree %s\tissues\n", tree), "mktree")
	tree = git(fmt.Sprintf("040000 tree %s\t.tick\n", tree), "mktree")
	git("", "update-ref", "refs/remotes/origin/main", git("", "commit-tree", tree, "-m", "every short id"))

	out, _, err := runCaptured(t, "create", "A new tick")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if id := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0]); len(id) != 4 {
		t.Errorf("id = %q, want four characters: origin uses every shorter one", id)
	}
}
