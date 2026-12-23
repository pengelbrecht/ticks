package tick

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	for _, kv := range localGitEnv() {
		if kv != "GIT_ALLOW_PROTOCOL=" {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeTick(t *testing.T, root, id string) {
	t.Helper()
	dir := filepath.Join(root, ".tick", "issues")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A checkout that is behind: origin has a tick the working tree has never seen.
func TestIDTakenSeesOriginOfACheckoutThatIsBehind(t *testing.T) {
	for _, sub := range []string{"", "project"} {
		top := t.TempDir()
		origin, checkout := filepath.Join(top, "origin"), filepath.Join(top, "checkout")
		if err := os.MkdirAll(origin, 0o755); err != nil {
			t.Fatal(err)
		}
		git(t, origin, "init", "-q", "-b", "main")
		writeTick(t, filepath.Join(origin, sub), "aaa")
		git(t, origin, "add", "-A")
		git(t, origin, "commit", "-qm", "one")
		git(t, top, "clone", "-q", origin, checkout)
		writeTick(t, filepath.Join(origin, sub), "bbb")
		git(t, origin, "add", "-A")
		git(t, origin, "commit", "-qm", "two")
		git(t, checkout, "fetch", "-q")
		writeTick(t, filepath.Join(checkout, sub), "ccc")

		taken := IDTaken(filepath.Join(checkout, sub))
		for id, want := range map[string]bool{"aaa": true, "bbb": true, "ccc": true, "ddd": false} {
			if got := taken(id); got != want {
				t.Errorf("store %q: IDTaken(%s) = %v, want %v", sub, id, got, want)
			}
		}
	}
}

// A git hook of one repository that runs tk in another hands down its GIT_DIR.
func TestIDTakenIgnoresTheRepositoryOfASurroundingHook(t *testing.T) {
	repo := func(id string) string {
		dir := t.TempDir()
		git(t, dir, "init", "-q", "-b", "main")
		writeTick(t, dir, id)
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-qm", "one")
		git(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
		if err := os.RemoveAll(filepath.Join(dir, ".tick")); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	here, other := repo("aaa"), repo("bbb")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	taken := IDTaken(here)
	if !taken("aaa") || taken("bbb") {
		t.Errorf("aaa = %v (want true), bbb = %v (want false)", taken("aaa"), taken("bbb"))
	}
}

// A clone without trees: git would fetch the missing ones from origin.
func TestIDTakenNeverAsksTheNetwork(t *testing.T) {
	top := t.TempDir()
	origin, checkout, called := filepath.Join(top, "origin"), filepath.Join(top, "checkout"), filepath.Join(top, "called")
	if err := os.MkdirAll(origin, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, origin, "init", "-q", "-b", "main")
	git(t, origin, "config", "uploadpack.allowFilter", "true")
	git(t, origin, "config", "uploadpack.allowAnySHA1InWant", "true")
	writeTick(t, origin, "aaa")
	git(t, origin, "add", "-A")
	git(t, origin, "commit", "-qm", "one")
	git(t, top, "clone", "-q", "--filter=tree:0", "--no-checkout", "file://"+origin, checkout)
	wrapper := filepath.Join(top, "upload-pack")
	script := "#!/bin/sh\n: > '" + called + "'\nexec git-upload-pack \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, checkout, "config", "remote.origin.uploadpack", wrapper)
	if IDTaken(checkout)("aaa") {
		t.Error("aaa is known although its tree was never fetched")
	}
	if _, err := os.Stat(called); err == nil {
		t.Error("origin was asked")
	}
}

func TestIDTakenWithoutGitUsesTheWorkingTree(t *testing.T) {
	root := t.TempDir()
	writeTick(t, root, "aaa")
	taken := IDTaken(root)
	if !taken("aaa") || taken("bbb") {
		t.Errorf("aaa = %v (want true), bbb = %v (want false)", taken("aaa"), taken("bbb"))
	}
}
