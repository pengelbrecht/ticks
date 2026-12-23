package tick

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// IDTaken returns a function that reports whether a tick ID is in use, either
// in the working tree at root or on the default branch of origin as last
// fetched. A checkout that is behind does not have origin's newer ticks: an ID
// that looks free there can already name another tick; a later merge then
// conflicts and one of the two is easily lost. The default branch is
// looked for as origin/HEAD, main and master, and every one of them that exists
// counts. The network is never used. Without git, without a remote or without a fetched default branch only
// the working tree counts.
func IDTaken(root string) func(string) bool {
	onOrigin := originIDs(root)
	return func(id string) bool {
		if onOrigin[id] {
			return true
		}
		_, err := os.Stat(filepath.Join(root, ".tick", "issues", id+".json"))
		return err == nil
	}
}

func originIDs(root string) map[string]bool {
	ids := map[string]bool{}
	for _, ref := range []string{"refs/remotes/origin/HEAD", "refs/remotes/origin/main", "refs/remotes/origin/master"} {
		// ls-tree without --full-tree resolves the path from the directory git
		// runs in, so a store below the top of the repository is found too.
		cmd := exec.Command("git", "-C", root, "ls-tree", "--name-only", ref, "--", ".tick/issues/")
		cmd.Env = localGitEnv()
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if name := filepath.Base(line); strings.HasSuffix(name, ".json") {
				ids[strings.TrimSuffix(name, ".json")] = true
			}
		}
	}
	return ids
}

// localGitEnv is the environment for a git command that reads the repository it
// is pointed at and nothing else. A git hook hands down the repository it runs
// for (GIT_DIR and its companions), which need not be this one. And in a clone
// without trees git fetches a missing one from origin unasked; with no protocol
// allowed the command fails instead, and the caller goes on without it.
func localGitEnv() []string {
	env := []string{"GIT_ALLOW_PROTOCOL="}
	for _, kv := range os.Environ() {
		switch name, _, _ := strings.Cut(kv, "="); name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALLOW_PROTOCOL":
		default:
			env = append(env, kv)
		}
	}
	return env
}
