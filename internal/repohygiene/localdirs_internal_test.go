package repohygiene

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The message for a file under a local directory says .gitignore ignores it,
// so git has to say a file there is ignored, by .gitignore, and by `/<dir>/`,
// the whole directory: the message is about any file under it, and a pattern
// that ignores the probe alone (`*.sh`, `/<dir>/release.sh`) says nothing of
// the rest.
func TestEveryLocalDirIsIgnored(t *testing.T) {
	for _, d := range localDirs {
		t.Run(d, func(t *testing.T) {
			wantIgnoredBy(t, d+"/release.sh", "/"+d+"/")
		})
	}
}

// The message for a tool's settings says the same, at every depth: the entry is
// the pattern itself, with no leading slash.
func TestEveryLocalSettingIsIgnored(t *testing.T) {
	for _, s := range localSettings {
		for _, parent := range []string{"", "examples/hello/"} {
			probe := parent + s
			if strings.HasSuffix(s, "/") {
				probe += "release.sh"
			}
			t.Run(probe, func(t *testing.T) {
				wantIgnoredBy(t, probe, s)
			})
		}
	}
}

// wantIgnoredBy fails unless the pattern that decides about probe is pattern, in
// the repository's own .gitignore. git decides, not a reading of the file, so a
// later `!` pattern that takes the path back is seen; the pattern has to come
// from .gitignore, not from .git/info/exclude or a global or system setting
// (those are kept out too).
func wantIgnoredBy(t *testing.T, probe, pattern string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-c", "core.excludesFile=", "check-ignore", "--no-index", "--verbose", probe)
	cmd.Dir = root
	// GIT_DIR and GIT_WORK_TREE from the environment (a hook's) would point
	// git at another repository.
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GIT_DIR=") && !strings.HasPrefix(e, "GIT_WORK_TREE=") {
			env = append(env, e)
		}
	}
	cmd.Env = append(env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		t.Fatalf(".gitignore does not ignore %s, but the message for it says it does", probe)
	default:
		t.Fatalf("git check-ignore: %v", err)
	}
	// <source>:<line>:<pattern>\t<path>
	fields, _, _ := strings.Cut(string(out), "\t")
	parts := strings.SplitN(fields, ":", 3)
	if len(parts) != 3 || parts[0] != ".gitignore" {
		t.Errorf("%s is ignored by %q, not by .gitignore, which the message names", probe, out)
	} else if parts[2] != pattern {
		t.Errorf("%s is ignored by the pattern %q, not by %s: %s", probe, parts[2], pattern, out)
	}
}
