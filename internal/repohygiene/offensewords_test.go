package repohygiene_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/suruseas/opossum/internal/repohygiene"
)

// Each refusal names the file and then what it is being refused for, and where
// two of those are the same kind of value — two paths, two directories, two
// numbers — the message still reads with them exchanged. The table above only
// asks for one word of each; these hold the pieces in their places (#559).
func TestTheOffenseMessagesKeepEachPieceInItsPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		size int64
		head []byte
		want []string
	}{
		{
			"a binary names the file, the sniff size, the file again and where art belongs",
			"fakeshim", 2_700_000, []byte("\xcf\xfa\xed\xfe\x00\x00"),
			[]string{
				fmt.Sprintf("fakeshim looks like a binary file (a NUL byte in the first %d bytes).", repohygiene.SniffBytes),
				"then `git rm --cached fakeshim`.",
				"put it under docs/assets and give it an image",
			},
		},
		{
			"runtime state names the file and the directory, twice each",
			".opossum/state.json", 40, []byte("{}"),
			[]string{
				".opossum/state.json is under .opossum/, where opossum keeps",
				"Remove it (`git rm --cached .opossum/state.json`) and let opossum write its own. Add .opossum/ to",
			},
		},
		{
			"a local file names the file, the directory and the file again",
			"scripts/release.sh", 4_000, []byte("#!/bin/bash\n"),
			[]string{
				"scripts/release.sh is a local file, and local files are not tracked.",
				"  scripts holds files kept on your own disk that are not part of the project; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached scripts/release.sh`)",
			},
		},
		{
			"a local file names the directory it is under, not the first or the list",
			"articles/launch.md", 4_000, []byte("# Launch\n"),
			[]string{
				"articles/launch.md is a local file, and local files are not tracked.",
				"  articles holds files kept on your own disk that are not part of the project; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached articles/launch.md`)",
			},
		},
		{
			"a local file further down names the local directory, not its own",
			"articles/drafts/next.md", 900, []byte("# Next\n"),
			[]string{
				"articles/drafts/next.md is a local file, and local files are not tracked.",
				"  articles holds files kept on your own disk that are not part of the project; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached articles/drafts/next.md`)",
				"something users of opossum need, it belongs somewhere they would look for it, not here.",
			},
		},
		{
			"a tool's settings name the file, the settings directory and the file again",
			"examples/hello/.claude/settings.json", 900, []byte("{}\n"),
			[]string{
				"examples/hello/.claude/settings.json is a local file, and local files are not tracked.",
				"  .claude/ is read by a tool on your own disk, and can be private; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached examples/hello/.claude/settings.json`)",
			},
		},
		{
			"a tool's notes name their own entry, not another file's",
			"docs/CLAUDE.md", 900, []byte("# Notes\n"),
			[]string{
				"docs/CLAUDE.md is a local file, and local files are not tracked.",
				"  CLAUDE.md is read by a tool on your own disk, and can be private; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached docs/CLAUDE.md`); it stays on disk, ignored.",
			},
		},
		{
			"a tool's settings name the entry that matched, not the first of the list",
			"examples/hello/.mcp.json", 900, []byte("{}\n"),
			[]string{
				"examples/hello/.mcp.json is a local file, and local files are not tracked.",
				"  .mcp.json is read by a tool on your own disk, and can be private; .gitignore ignores it.",
				"Remove it from the index (`git rm --cached examples/hello/.mcp.json`)",
			},
		},
		{
			"a large file names its size and then the limit",
			"docs/huge.md", repohygiene.MaxTrackedBytes + 1, []byte("# hello"),
			[]string{
				fmt.Sprintf("docs/huge.md is %d bytes, over the %d-byte limit for a tracked file.", repohygiene.MaxTrackedBytes+1, repohygiene.MaxTrackedBytes),
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := repohygiene.Offense(tc.path, tc.size, tc.head)
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("Offense(%q) should read %q in its place, got:\n%s", tc.path, want, got)
				}
			}
		})
	}
}

// The invisible-literal message carries the byte offset, the line, and the two
// line numbers of the od window: four ints on one call, and with the character
// on the second line at byte 3 every one of them is different.
func TestTheInvisibleLiteralMessageKeepsItsNumbersInPlace(t *testing.T) {
	got := repohygiene.InvisibleLiteral("fixture.txt", []byte("ab\n\ue000"))
	for _, want := range []string{
		"fixture.txt carries a literal U+E000 — the first at byte 3 (line 2) — and nothing can see it.",
		"`LC_ALL=C od -v -c fixture.txt | sed -n '1,2p'`",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the message should read %q in its place, got:\n%s", want, got)
		}
	}
}
