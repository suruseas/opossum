package runtime

// Evals for InspectIP against the real `container inspect` JSON shape. The
// regression these guard: a service with a published port exposes a
// hostAddress of "0.0.0.0", which must never be reported as the container's IP.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/suruseas/opossum/internal/suitedir"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeShimBin is the compiled fake `container` shim, built once for the package.
// A compiled binary spawns in ~1-2ms versus ~50-80ms for a /bin/sh script, and
// the suite spawns it many times — so this dominates the runtime tests' cost.
var fakeShimBin string

func TestMain(m *testing.M) {
	d, err := suitedir.Make("opossum-rt-test-")
	if err != nil {
		panic(err)
	}
	fakeShimBin = filepath.Join(d, "fakeshim")
	if out, berr := exec.Command("go", "build", "-o", fakeShimBin, "./testdata/fakeshim").CombinedOutput(); berr != nil {
		os.RemoveAll(d)
		panic(fmt.Sprintf("building fake shim: %v\n%s", berr, out))
	}
	code := m.Run()
	os.RemoveAll(d)
	os.Exit(code)
}

// recordWriter records each Write call separately, to verify FollowLogs emits one
// whole line per Write (so concurrent streams can't interleave mid-line).
type recordWriter struct{ writes []string }

func (rw *recordWriter) Write(p []byte) (int, error) {
	rw.writes = append(rw.writes, string(p))
	return len(p), nil
}

func TestFollowLogsWholeLineWrites(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "logs.txt")
	if err := os.WriteFile(outFile, []byte("a\nbb\nccc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Runtime{Bin: fakeShimBin, Env: []string{"SHIM_OUT=" + outFile}}
	rec := &recordWriter{}
	if err := r.FollowLogs(context.Background(), "x", LogsOptions{Follow: true}, rec, "P | "); err != nil {
		t.Fatalf("FollowLogs: %v", err)
	}
	// Each line is written once, whole, with the prefix — no torn writes.
	want := []string{"P | a\n", "P | bb\n", "P | ccc\n"}
	if !reflect.DeepEqual(rec.writes, want) {
		t.Errorf("each line should be one whole write, got %q want %q", rec.writes, want)
	}
}

// exitShim returns a Runtime whose `container` just exits 0 — for exercising the
// verbose command trace without caring about output.
func exitShim(t *testing.T) string {
	t.Helper()
	// The compiled shim with no SHIM_* env just exits 0.
	return fakeShimBin
}

func TestVerboseTracesCommands(t *testing.T) {
	shim := exitShim(t)
	var buf bytes.Buffer
	r := &Runtime{Bin: shim, Verbose: true, Trace: &buf}

	r.capture("inspect", "web.foo.opossum")
	// The whole buffer, not a phrase in it: `Contains` on the command is
	// satisfied by a line that has the command and something else on it, and
	// what this traces is meant to be exactly what ran.
	if got, want := buf.String(), "+ "+shim+" inspect web.foo.opossum\n"; got != want {
		t.Errorf("verbose trace = %q, want %q", got, want)
	}

	// The stream path (used by `up`, so it carries the key `container run …` line)
	// must trace too.
	buf.Reset()
	if err := r.stream("run", "-d", "--name", "web.foo.opossum", "web:latest"); err != nil {
		t.Fatalf("stream: %v", err)
	}
	if got, want := buf.String(), "+ "+shim+" run -d --name web.foo.opossum web:latest\n"; got != want {
		t.Errorf("stream trace = %q, want %q", got, want)
	}

	// A multi-line arg (e.g. a PEM env value) is quoted so the trace stays on one
	// line instead of spilling raw newlines.
	buf.Reset()
	r.capture("run", "-e", "KEY=line1\nline2")
	got := buf.String()
	if !strings.Contains(got, `"KEY=line1\nline2"`) {
		t.Errorf("multi-line arg should be quoted onto one line, got %q", got)
	}
	if n := strings.Count(got, "\n"); n != 1 {
		t.Errorf("trace should be a single line (one trailing newline), got %d newlines: %q", n, got)
	}

	// Other control characters (e.g. ESC) are quoted too, so the trace can't be
	// pushed onto another line or inject terminal escapes.
	buf.Reset()
	r.capture("run", "-e", "T=a\x1bb")
	if got := buf.String(); !strings.Contains(got, `"T=a\x1bb"`) {
		t.Errorf("control char should be quoted, got %q", got)
	}
}

func TestVerboseOffIsSilent(t *testing.T) {
	shim := exitShim(t)
	var buf bytes.Buffer
	r := &Runtime{Bin: shim, Verbose: false, Trace: &buf}
	r.capture("inspect", "x")
	if err := r.stream("version"); err != nil {
		t.Fatalf("stream: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("verbose off must be silent, got %q", buf.String())
	}
}

// replayShim returns a Runtime whose `container` prints the given output (to
// stdout; capture merges stderr anyway) and exits with the given code — used to
// replay real CLI outputs through the parsers. See testdata/real-cli-output.md.
func replayShim(t *testing.T, output string, exit int) *Runtime {
	t.Helper()
	dir := t.TempDir()
	outFile := filepath.Join(dir, "out.txt")
	if err := os.WriteFile(outFile, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Runtime{Bin: fakeShimBin, Env: []string{"SHIM_OUT=" + outFile, "SHIM_EXIT=" + strconv.Itoa(exit)}}
}

// inspectShim returns a Runtime whose `container` prints the given JSON for any
// invocation (enough to exercise InspectIP's `inspect` call).
func inspectShim(t *testing.T, json string) *Runtime {
	t.Helper()
	dir := t.TempDir()
	jsonFile := filepath.Join(dir, "inspect.json")
	if err := os.WriteFile(jsonFile, []byte(json), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Runtime{Bin: fakeShimBin, Env: []string{"SHIM_OUT=" + jsonFile}}
}

func TestInspectIPPrefersInterfaceOverPublishedPort(t *testing.T) {
	// Real shape: the interface IPv4 is under status.networks[].ipv4Address;
	// configuration.publishedPorts[].hostAddress is the 0.0.0.0 trap.
	js := `[{"status":{"state":"running","networks":[
		{"network":"demo-net","ipv4Address":"192.168.66.4/24","ipv6Address":"fdee::4/64","ipv4Gateway":"192.168.66.1"}]},
		"configuration":{"publishedPorts":[{"hostAddress":"0.0.0.0","hostPort":8080}]}}]`
	if got := inspectShim(t, js).InspectIP("web"); got != "192.168.66.4" {
		t.Errorf("InspectIP = %q, want 192.168.66.4 (not the published 0.0.0.0 or the gateway)", got)
	}
}

func TestInspectIPFallsBackToIPv6WhenNoIPv4(t *testing.T) {
	// This is the exact bug scenario: an IPv6-only interface plus a published
	// port. The old heuristic reported 0.0.0.0; we now report the IPv6 address.
	js := `[{"status":{"networks":[
		{"network":"demo-net","ipv4Address":"","ipv6Address":"fd48:2e4c::abcd/64"}]},
		"configuration":{"publishedPorts":[{"hostAddress":"0.0.0.0"}]}}]`
	got := inspectShim(t, js).InspectIP("web")
	if got == "0.0.0.0" {
		t.Fatalf("InspectIP returned the published 0.0.0.0 — the bug is not fixed")
	}
	if got != "fd48:2e4c::abcd" {
		t.Errorf("InspectIP = %q, want the IPv6 interface address", got)
	}
}

func TestInspectIPEmptyWhenNoAddress(t *testing.T) {
	for name, js := range map[string]string{
		"no networks": `[{"status":{"networks":[]}}]`,
		"empty array": `[]`,
		"not json":    `not json at all`,
	} {
		if got := inspectShim(t, js).InspectIP("x"); got != "" {
			t.Errorf("%s: InspectIP = %q, want empty", name, got)
		}
	}
}

// --- Fidelity evals: real CLI outputs (testdata/real-cli-output.md) must be
// handled correctly by the parsers. These guard against the fake shim drifting
// from the real `container` CLI, which previously hid a bug.

func TestFidelityDNSDomainExists(t *testing.T) {
	const realList = "DOMAIN\nopossum\n" // container system dns list, exit 0
	rt := replayShim(t, realList, 0)
	if !rt.DNSDomainExists("opossum") {
		t.Error("DNSDomainExists should find 'opossum' in the real dns-list output")
	}
	if rt.DNSDomainExists("nope") {
		t.Error("DNSDomainExists should not find an absent domain")
	}
	if replayShim(t, "", 1).DNSDomainExists("opossum") {
		t.Error("DNSDomainExists should be false when the command errors")
	}
}

func TestFidelitySystemRunning(t *testing.T) {
	// The real `container system status` output when the daemon is up: a table with
	// a `status running` field. SystemRunning must read that as running — on
	// 1.4.1, where the rows under it were renamed and more were added, as on
	// 1.3.1.
	const realStatus = "FIELD               VALUE\nstatus              running\nclient.version      1.4.1\nclient.build        release\nhost.architecture   arm64\nserver.version      1.4.1\npaths.appRoot       /Users/<user>/Library/Application Support/com.apple.container/\ncontainers.total    1\ncontainers.running  0\nimages.total        17\n"
	if !replayShim(t, realStatus, 0).SystemRunning() {
		t.Error("SystemRunning should be true for a `status running` report")
	}
	const realStatus131 = "FIELD              VALUE\nstatus             running\nappRoot            /Users/<user>\n"
	if !replayShim(t, realStatus131, 0).SystemRunning() {
		t.Error("SystemRunning should be true for the 1.3.1 `status running` report too")
	}
	const realStatus161 = "FIELD               VALUE\nstatus              running\nclient.version      1.6.1\nclient.build        release\nclient.commit       unspecified\nhost.os             Version 27.0.1 (Build 26A434)\nhost.architecture   arm64\nhost.cpus           8\nserver.version      1.6.1\nserver.build        release\nserver.commit       unspecified\nserver.appName      container-apiserver\npaths.appRoot       /Users/<user>/Library/Application Support/com.apple.container/\npaths.installRoot   /opt/homebrew/Cellar/container/1.6.1/\npaths.logRoot       \ncontainers.total    1\ncontainers.running  0\nimages.total        35\n"
	if !replayShim(t, realStatus161, 0).SystemRunning() {
		t.Error("SystemRunning should be true for the 1.6.1 `status running` report too")
	}
	const realStatus171 = "FIELD               VALUE\nstatus              running\nclient.version      1.7.1\nclient.build        release\nclient.commit       unspecified\nhost.os             Version 27.2 (Build 26B123)\nhost.architecture   arm64\nhost.cpus           8\nserver.version      1.7.1\nserver.build        release\nserver.commit       unspecified\nserver.appName      container-apiserver\npaths.appRoot       /Users/<user>/Library/Application Support/com.apple.container/\npaths.installRoot   /opt/homebrew/Cellar/container/1.7.1/\npaths.logRoot       \ncontainers.total    1\ncontainers.running  0\nimages.total        38\n"
	if !replayShim(t, realStatus171, 0).SystemRunning() {
		t.Error("SystemRunning should be true for the 1.7.1 `status running` report too")
	}
	const realStatus180 = "FIELD               VALUE\nstatus              running\nclient.version      1.8.0\nclient.build        release\nclient.commit       unspecified\nhost.os             Version 27.2.1 (Build 26B131)\nhost.architecture   arm64\nhost.cpus           8\nserver.version      1.8.0\nserver.build        release\nserver.commit       unspecified\nserver.appName      container-apiserver\npaths.appRoot       /Users/<user>/Library/Application Support/com.apple.container/\npaths.installRoot   /opt/homebrew/\npaths.logRoot       \ncontainers.total    1\ncontainers.running  0\nimages.total        43\n"
	if !replayShim(t, realStatus180, 0).SystemRunning() {
		t.Error("SystemRunning should be true for the 1.8.0 `status running` report too")
	}
	// 1.4.1 with the daemon down: exit 1 and a sentence, no table.
	if replayShim(t, "apiserver is not running and not registered with launchd\n", 1).SystemRunning() {
		t.Error("SystemRunning should be false for the 1.4.1 not-running report")
	}
	// A stopped system (some builds print `status stopped`, others error) is not running.
	if replayShim(t, "status             stopped\n", 0).SystemRunning() {
		t.Error("SystemRunning should be false for a `status stopped` report")
	}
	if replayShim(t, "Error: ...", 1).SystemRunning() {
		t.Error("SystemRunning should be false when `system status` errors")
	}
}

// The `--format json` report (container 1.4.1) is read first: `status`
// "running" is up, with the versions and counts; "unregistered" (exit 1,
// the apiserver down) is not. Where the flag is not there (1.3.1 refuses
// it with an error), the table is read as before.
func TestFidelitySystemStatusJSON(t *testing.T) {
	const realJSON = `{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.4.1"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 26.6.2 (Build 25G83)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/Cellar/container/1.4.1/"},"resources":{"containersRunning":0,"containersTotal":1,"images":18},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.4.1"},"status":"running"}` + "\n"
	st := replayShim(t, realJSON, 0).SystemStatus()
	if !st.Running || !st.FromJSON {
		t.Errorf("the real JSON report should read as running, from JSON: %+v", st)
	}
	if st.ClientVersion != "1.4.1" || st.ServerVersion != "1.4.1" {
		t.Errorf("versions = %q / %q, want 1.4.1 / 1.4.1", st.ClientVersion, st.ServerVersion)
	}
	if st.ContainersRunning != 0 || st.ContainersTotal != 1 || st.Images != 18 {
		t.Errorf("counts = %d/%d/%d, want 0/1/18", st.ContainersRunning, st.ContainersTotal, st.Images)
	}
	// 1.6.1 answers in the same shape (measured 2026-10-28).
	const realJSON161 = `{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.6.1"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 27.0.1 (Build 26A434)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/Cellar/container/1.6.1/"},"resources":{"containersRunning":0,"containersTotal":1,"images":35},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.6.1"},"status":"running"}` + "\n"
	if st := replayShim(t, realJSON161, 0).SystemStatus(); !st.Running || !st.FromJSON || st.ClientVersion != "1.6.1" || st.ServerVersion != "1.6.1" || st.ContainersTotal != 1 || st.Images != 35 {
		t.Errorf("the 1.6.1 JSON report should read as running 1.6.1 with 1 container and 35 images: %+v", st)
	}
	// So does 1.7.1 (measured 2026-11-08).
	const realJSON171 = `{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.7.1"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 27.2 (Build 26B123)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/Cellar/container/1.7.1/"},"resources":{"containersRunning":0,"containersTotal":1,"images":38},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.7.1"},"status":"running"}`
	if st := replayShim(t, realJSON171, 0).SystemStatus(); !st.Running || !st.FromJSON || st.ClientVersion != "1.7.1" || st.ServerVersion != "1.7.1" || st.ContainersTotal != 1 || st.Images != 38 {
		t.Errorf("the 1.7.1 JSON report should read as running 1.7.1 with 1 container and 38 images: %+v", st)
	}
	// So does 1.8.0 (measured 2026-12-18).
	const realJSON180 = `{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.8.0"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 27.2.1 (Build 26B131)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/"},"resources":{"containersRunning":0,"containersTotal":1,"images":43},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.8.0"},"status":"running"}`
	if st := replayShim(t, realJSON180, 0).SystemStatus(); !st.Running || !st.FromJSON || st.ClientVersion != "1.8.0" || st.ServerVersion != "1.8.0" || st.ContainersTotal != 1 || st.Images != 43 {
		t.Errorf("the 1.8.0 JSON report should read as running 1.8.0 with 1 container and 43 images: %+v", st)
	}
	// Down: exit 1 and `{"status":"unregistered"}`.
	if st := replayShim(t, "{\"status\":\"unregistered\"}\n", 1).SystemStatus(); st.Running || !st.FromJSON {
		t.Errorf("the unregistered report should read as not running, from JSON: %+v", st)
	}
	// A JSON status other than running is not running either, whatever the
	// exit code says.
	if replayShim(t, "{\"status\":\"stopped\"}\n", 0).SystemStatus().Running {
		t.Error("a JSON status of stopped should not read as running")
	}
	// Without `--format` (1.3.1) the same shim answers the table for both
	// calls: read as the table, not as JSON, and running.
	const realStatus131 = "FIELD              VALUE\nstatus             running\nappRoot            /Users/<user>\n"
	if st := replayShim(t, realStatus131, 0).SystemStatus(); !st.Running || st.FromJSON || st.Images != -1 {
		t.Errorf("the 1.3.1 table should read as running, not from JSON, counts unknown: %+v", st)
	}
	// Text that starts like JSON but is not the report is not read as one.
	if st, ok := ParseSystemStatusJSON("{\"foo\":1}"); ok || st.Running {
		t.Errorf("JSON without a status should not be the report: %+v %v", st, ok)
	}
	// A CLI that refuses the flag (1.3.1: an error and no table for the
	// first call) is asked again without it, and read as the table.
	dir := t.TempDir()
	script := filepath.Join(dir, "container131")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = --format ] && { echo \"Error: Unknown option '--format'\" >&2; exit 64; }; done\nprintf 'FIELD              VALUE\\nstatus             running\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if st := (&Runtime{Bin: script}).SystemStatus(); !st.Running || st.FromJSON {
		t.Errorf("a CLI without --format should be read as the table on the second call: %+v", st)
	}
	// A CLI that answers JSON only when asked for it (1.4.1): the flag must
	// be sent, or the table comes back and the versions are lost.
	both := filepath.Join(dir, "container141")
	if err := os.WriteFile(both, []byte("#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = json ] && { printf '%s\\n' '"+`{"status":"running","client":{"version":"1.4.1"},"server":{"version":"1.4.1"}}`+"'; exit 0; }; done\nprintf 'FIELD              VALUE\\nstatus             running\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if st := (&Runtime{Bin: both}).SystemStatus(); !st.FromJSON || st.ServerVersion != "1.4.1" {
		t.Errorf("the flag was not sent, or its answer not read: %+v", st)
	}
	// The callers go through SystemRunning: a CLI whose table says stopped
	// but whose JSON says running reads as running there too — the JSON is
	// what is read, not the table.
	dis := filepath.Join(dir, "container141dis")
	if err := os.WriteFile(dis, []byte("#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = json ] && { printf '%s\\n' '{\"status\":\"running\"}'; exit 0; }; done\nprintf 'FIELD  VALUE\\nstatus  stopped\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !(&Runtime{Bin: dis}).SystemRunning() {
		t.Error("SystemRunning should read the JSON (running), not the table (stopped)")
	}
	// A report without resources leaves the counts unknown (-1), not 0.
	if st := replayShim(t, "{\"status\":\"unregistered\"}\n", 1).SystemStatus(); st.Images != -1 || st.ContainersTotal != -1 {
		t.Errorf("counts should be -1 without resources: %+v", st)
	}
}

// An edited copy of the real 1.4.1 report above, not a measured one: the
// client and server versions differ, and something is running. The unedited
// report has the same version on both sides and a zero running count, so
// reading the server's version from the client's field, or writing a constant
// 0 for the running count, would leave the test above green. One subtest per
// field so a failure names the field that was misread.
func TestFidelitySystemStatusJSONDistinctFields(t *testing.T) {
	const editedJSON = `{"client":{"appName":"container","build":"release","commit":"unspecified","version":"1.4.1"},"host":{"architecture":"arm64","cpus":8,"operatingSystem":"Version 26.6.2 (Build 25G83)"},"paths":{"appRoot":"/Users/<user>/Library/Application Support/com.apple.container/","installRoot":"/opt/homebrew/Cellar/container/1.4.1/"},"resources":{"containersRunning":2,"containersTotal":3,"images":18},"server":{"appName":"container-apiserver","build":"release","commit":"unspecified","version":"1.6.1"},"status":"running"}` + "\n"
	st := replayShim(t, editedJSON, 0).SystemStatus()
	t.Run("server version comes from the server field", func(t *testing.T) {
		if st.ClientVersion != "1.4.1" || st.ServerVersion != "1.6.1" {
			t.Errorf("versions = %q / %q, want 1.4.1 / 1.6.1", st.ClientVersion, st.ServerVersion)
		}
	})
	t.Run("running count comes from the resources", func(t *testing.T) {
		if st.ContainersRunning != 2 || st.ContainersTotal != 3 {
			t.Errorf("counts = %d running / %d total, want 2 / 3", st.ContainersRunning, st.ContainersTotal)
		}
	})
}

// `network inspect` on container 1.4.1: a network made with --subnet carries
// it under configuration, one the runtime chose only under status, and the
// IPv6 one under status is written with the gateway's address (`fd00:1::1/64`).
func TestInspectNetworkSubnets(t *testing.T) {
	for _, tc := range []struct {
		name, out string
		exit      int
		want      NetworkSubnets
		ok        bool
	}{
		// The declared subnets win over the status ones — written here as
		// different values so that reading the wrong side is seen.
		{"declared subnets under configuration", `[{"configuration":{"name":"a","ipv4Subnet":"10.99.0.0/24","ipv6Subnet":"fd00:1::/64"},"status":{"ipv4Subnet":"10.98.0.0/24","ipv6Subnet":"fd00:2::1/64"}}]`, 0, NetworkSubnets{V4: "10.99.0.0/24", V6: "fd00:1::/64"}, true},
		{"runtime-chosen subnets under status only", `[{"configuration":{"name":"a"},"status":{"ipv4Gateway":"192.168.66.1","ipv4Subnet":"192.168.66.0/24","ipv6Subnet":"fd7a:1::1/64"}}]`, 0, NetworkSubnets{V4: "192.168.66.0/24", V6: "fd7a:1::/64"}, true},
		{"a network that is not there", "Error: network not found: a", 1, NetworkSubnets{}, false},
		{"output with no subnet", `[{"configuration":{"name":"a"},"status":{}}]`, 0, NetworkSubnets{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := replayShim(t, tc.out, tc.exit).InspectNetworkSubnets("a")
			if ok != tc.ok || got != tc.want {
				t.Errorf("got %+v ok=%v, want %+v ok=%v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

// `network inspect` on container 1.4.1 carries the labels a network was made
// with under configuration (`--label k=v` reads back as `"k" : "v"`; one made
// with none has an empty object). A network the runtime does not answer for is
// "not told", which is not "not labelled": the caller removes a network only
// on a label it read.
func TestNetworkLabels(t *testing.T) {
	const labelled = "[\n  {\n    \"configuration\" : {\n      \"creationDate\" : \"2026-09-27T02:36:03Z\",\n      \"labels\" : {\n        \"opossum.project\" : \"demo\",\n        \"tier\" : \"back\"\n      },\n      \"mode\" : \"nat\",\n      \"name\" : \"a\"\n    },\n    \"status\" : {\n      \"ipv4Subnet\" : \"192.168.68.0/24\"\n    }\n  }\n]\n"
	for _, tc := range []struct {
		name, out string
		exit      int
		want      map[string]string
		ok        bool
	}{
		{"labels the network was made with", labelled, 0, map[string]string{"opossum.project": "demo", "tier": "back"}, true},
		{"a network made with none", "[\n  {\n    \"configuration\" : {\n      \"labels\" : {\n\n      },\n      \"name\" : \"a\"\n    }\n  }\n]\n", 0, map[string]string{}, true},
		{"labels in the status are not the network's", `[{"configuration":{"name":"a"},"status":{"labels":{"opossum.project":"demo"}}}]`, 0, nil, true},
		{"a network that is not there", "Error: network not found: a", 1, nil, false},
		{"an answer that is not the document", "warning: something\n", 0, nil, false},
		{"an empty list", "[]", 0, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := replayShim(t, tc.out, tc.exit).NetworkLabels("a")
			if ok != tc.ok || !maps.Equal(got, tc.want) {
				t.Errorf("got %v ok=%v, want %v ok=%v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

// `network inspect` on container 1.4.1 names the mode a network was made in:
// `hostOnly` for `--internal`, `nat` for the rest. A mode it does not read, and
// a network it cannot inspect, are "not known", which is not "not host-only".
func TestNetworkHostOnly(t *testing.T) {
	for _, tc := range []struct {
		name, out       string
		exit            int
		hostOnly, known bool
	}{
		{"made with --internal", "[\n  {\n    \"configuration\" : {\n      \"labels\" : {\n\n      },\n      \"mode\" : \"hostOnly\",\n      \"name\" : \"a\"\n    }\n  }\n]\n", 0, true, true},
		{"made without", "[\n  {\n    \"configuration\" : {\n      \"mode\" : \"nat\",\n      \"name\" : \"a\"\n    }\n  }\n]\n", 0, false, true},
		{"a mode it does not know", `[{"configuration":{"mode":"bridged","name":"a"}}]`, 0, false, false},
		{"no mode named", `[{"configuration":{"name":"a"}}]`, 0, false, false},
		{"a mode in the status is not the network's", `[{"configuration":{"name":"a"},"status":{"mode":"hostOnly"}}]`, 0, false, false},
		{"a network that is not there", "Error: network not found: a", 1, false, false},
		{"an answer that is not the document", "warning: something\n", 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hostOnly, known := replayShim(t, tc.out, tc.exit).NetworkHostOnly("a")
			if hostOnly != tc.hostOnly || known != tc.known {
				t.Errorf("got hostOnly=%v known=%v, want hostOnly=%v known=%v", hostOnly, known, tc.hostOnly, tc.known)
			}
		})
	}
}

func TestFidelityEnsureNetwork(t *testing.T) {
	// Real "already exists" failure must be treated as success, and reported as
	// NOT created (so callers don't roll it back).
	if created, err := replayShim(t, "Error: network demo-net already exists", 1).EnsureNetwork("demo-net", false); err != nil || created {
		t.Errorf("EnsureNetwork on existing should be (false, nil), got (%v, %v)", created, err)
	}
	// A fresh create (exit 0) succeeds and reports created.
	if created, err := replayShim(t, "demo-net", 0).EnsureNetwork("demo-net", false); err != nil || !created {
		t.Errorf("EnsureNetwork on fresh create should be (true, nil), got (%v, %v)", created, err)
	}
	// An unexpected failure is surfaced.
	if _, err := replayShim(t, "Error: something went wrong", 1).EnsureNetwork("demo-net", false); err == nil {
		t.Error("EnsureNetwork should surface an unexpected error")
	}
	// The subnet-overlap refusal (container 1.4.1) names an *existing* network
	// but is a failure: the network was not made. It must surface, wording
	// and all, rather than pass as "already there".
	overlap := "Error: IPv4 subnet 10.91.0.0/24 overlaps an existing network with subnet 10.91.0.0/24"
	if _, err := replayShim(t, overlap, 1).EnsureNetworkLabeled("demo-net", false, nil, NetworkSubnets{V4: "10.91.0.0/24"}); err == nil || !strings.Contains(err.Error(), "overlaps an existing network") {
		t.Errorf("a subnet overlap is a failure, not an existing network; got err=%v", err)
	}
}

func TestFidelityNetworkAlreadyGone(t *testing.T) {
	// The real missing-network error (does NOT contain "not found").
	const realMissing = `Error: failed to delete one or more networks: ["demo-net"]`
	if !networkAlreadyGone(realMissing) {
		t.Error("networkAlreadyGone should recognize the real missing-network error (no spurious warning on clean re-down)")
	}
	if !networkAlreadyGone("Error: network demo-net not found") {
		t.Error("networkAlreadyGone should also recognize a 'not found' phrasing")
	}
	// The real in-use refusal (container 1.4.1, a container attached, running
	// or stopped): two lines, neither carrying the absent wording — the
	// runtime says `delete failed for` here and `failed to delete` there, and
	// that word order is all that tells the two apart. A network that could
	// not be removed is a warning, not silence.
	const realInUse = "failed to delete network: [\"id\": demo-net, \"error\": invalidState: \"cannot delete subnet demo-net with referring containers: web\"]\n" +
		"Error: delete failed for one or more networks: [\"demo-net\"]"
	if networkAlreadyGone(realInUse) {
		t.Error("networkAlreadyGone must NOT swallow the real in-use refusal (the network is still there)")
	}
	if networkAlreadyGone("Error: network is still in use by container x") {
		t.Error("networkAlreadyGone must NOT swallow an unrelated failure")
	}
}

// `volume delete` on container 1.4.1: the absent volume and the in-use one
// share the shape `… one or more volumes: […]` and differ, as networks do, by
// `failed to delete` against `delete failed for` — and the in-use one alone
// says `in use`. Only that one earns the warning.
func TestFidelityResourceInUse(t *testing.T) {
	const realAbsent = `Error: failed to delete one or more volumes: ["demo_data"]`
	if resourceInUse(realAbsent) {
		t.Error("an absent volume is not in use; a clean re-run of `down -v` must stay quiet")
	}
	const realInUse = "failed to delete volume: [\"id\": demo_data, \"error\": invalidArgument: \"volume 'demo_data' is currently in use and cannot be accessed by another container, or deleted\"]\n" +
		"Error: delete failed for one or more volumes: [\"demo_data\"]"
	if !resourceInUse(realInUse) {
		t.Error("the real in-use refusal must earn the warning")
	}
	// A volume removed cleanly echoes its name (exit 0) and never reaches
	// the check; the network wording for in-use must not be mistaken for it.
	if resourceInUse(`Error: delete failed for one or more networks: ["demo-net"]`) {
		t.Error("a network refusal without `in use` is not a volume in use")
	}
}

func TestFidelityInspectIPContainerNotFound(t *testing.T) {
	// Real inspect error for a missing/stopped container.
	if got := replayShim(t, "Error: container not found: web.opossum", 1).InspectIP("web.opossum"); got != "" {
		t.Errorf("InspectIP on 'container not found' = %q, want empty", got)
	}
}

// --- Direct argument-assembly evals for the runtime wrapper. Until now these
// methods were only exercised indirectly through the orchestrator; here we
// assert the exact `container` argv each one emits, at the runtime layer.

// loggingShim records each invocation's arguments (one space-joined line) and
// exits 0.
func loggingShim(t *testing.T) (*Runtime, func() []string) {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "args.log")
	rt := &Runtime{Bin: fakeShimBin, Env: []string{"SHIM_LOG=" + logPath}}
	read := func() []string {
		b, err := os.ReadFile(logPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			t.Fatal(err)
		}
		return splitLines(string(b))
	}
	return rt, read
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func lastLine(t *testing.T, read func() []string) string {
	t.Helper()
	lines := read()
	if len(lines) == 0 {
		t.Fatal("no invocation was recorded")
	}
	return lines[len(lines)-1]
}

// The MAC rides on the first --network as `,mac=`; `none` has no interface
// to carry it, so it stays bare there (the load refuses that pair, and the
// runtime layer holds the line on its own).
func TestRunPutsTheMacOnTheFirstNetworkAndNotOnNone(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Run(RunOptions{Name: "w", Image: "a", Networks: []string{"demo-net", "back"}, MacAddress: "02:42:ac:11:00:77"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := lastLine(t, read); !strings.Contains(got, "--network=demo-net,mac=02:42:ac:11:00:77 --network=back ") {
		t.Errorf("want the MAC on the first network only, got: %s", got)
	}
	// One network is still the first network — the guard is on `none`, not
	// on there being several.
	if err := rt.Run(RunOptions{Name: "w", Image: "a", Networks: []string{"demo-net"}, MacAddress: "02:42:ac:11:00:77"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := lastLine(t, read); !strings.Contains(got, "--network=demo-net,mac=02:42:ac:11:00:77 ") {
		t.Errorf("want the MAC on a lone network, got: %s", got)
	}
	if err := rt.Run(RunOptions{Name: "w", Image: "a", Networks: []string{"none"}, MacAddress: "02:42:ac:11:00:77"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := lastLine(t, read); !strings.Contains(got, "--network=none ") || strings.Contains(got, "mac=") {
		t.Errorf("want --network=none bare, got: %s", got)
	}
}

func TestRunAssemblesFullArgv(t *testing.T) {
	rt, read := loggingShim(t)
	err := rt.Run(RunOptions{
		Name:      "db.demo.opossum",
		Image:     "postgres:16",
		Networks:  []string{"demo-net"},
		DNSDomain: "opossum",
		DNSSearch: "demo.opossum",
		Env:       []string{"A=1", "B=2"},
		Ports:     []string{"5432:5432"},
		Volumes:   []string{"/host:/data"},
		Command:   []string{"postgres", "-c", "log=all"},
		Labels:    []string{"opossum.project=demo"},
		Detach:    true,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := lastLine(t, read)
	want := "run -d --name db.demo.opossum --network=demo-net --dns-domain opossum --dns-search demo.opossum " +
		"--env=A=1 --env=B=2 -p 5432:5432 -v /host:/data --label=opossum.project=demo postgres:16 postgres -c log=all"
	if got != want {
		t.Errorf("Run argv mismatch\n got: %s\nwant: %s", got, want)
	}
}

// TestRunArgvBranches pins the run flags that TestRunAssemblesFullArgv leaves
// unset: platform/rosetta, -m/-c, --tmpfs, -i/-t, --ssh. A regression that drops
// or swaps any of these (e.g. mem_limit/cpus wiring) would otherwise ship green.
func TestRunArgvBranches(t *testing.T) {
	cases := []struct {
		name string
		opts RunOptions
		want string
	}{
		{
			"amd64 enables rosetta plus resource and stdio flags",
			RunOptions{Name: "web", Image: "web:latest", Platform: "linux/amd64",
				Memory: "512M", CPUs: "2", Tmpfs: []string{"/tmp"},
				Interactive: true, TTY: true, SSH: true},
			"run -i -t --ssh --name web --platform linux/amd64 --rosetta -m 512M -c 2 --tmpfs=/tmp web:latest",
		},
		{
			// The other spelling of the same architecture. The runtime takes the
			// value as written and compose does not normalise it, so a service
			// asking this way has to get Rosetta too — and the orchestrator asks
			// the same question of the same value when it decides whether to
			// suggest amd64, which is why they share one predicate.
			"x86_64 is the same request and gets rosetta too",
			RunOptions{Name: "web", Image: "web:latest", Platform: "linux/x86_64"},
			"run --name web --platform linux/x86_64 --rosetta web:latest",
		},
		{
			"arm64 does not add rosetta",
			RunOptions{Name: "web", Image: "web:latest", Platform: "linux/arm64"},
			"run --name web --platform linux/arm64 web:latest",
		},
		{
			"memory and cpus map to -m and -c (not swapped)",
			RunOptions{Name: "db", Image: "postgres:16", Memory: "1G", CPUs: "4", Detach: true},
			"run -d --name db -m 1G -c 4 postgres:16",
		},
		{
			"init/read-only/user/workdir/cap-add/cap-drop passthroughs",
			RunOptions{Name: "app", Image: "app", Init: true, ReadOnly: true,
				User: "1000:1000", WorkingDir: "/app",
				CapAdd: []string{"NET_ADMIN"}, CapDrop: []string{"ALL"}},
			"run --init --read-only --user=1000:1000 --workdir=/app --cap-add NET_ADMIN --cap-drop ALL --name app app",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rt, read := loggingShim(t)
			if err := rt.Run(c.opts); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := lastLine(t, read); got != c.want {
				t.Errorf("argv mismatch\n got: %s\nwant: %s", got, c.want)
			}
		})
	}
}

// List and VolumeExists must parse the REAL `container` output shapes, not only
// the simplified fake-shim ones the orchestrator tests use. These replay captured
// real output (see testdata/real-cli-output.md) through the parsers, so a refactor
// that only fits the shim would be caught.
func TestListParsesRealLsJSON(t *testing.T) {
	// A real `ls -a --format json` object carries many extra fields; List reads
	// only configuration.id, status.state, configuration.labels.
	real := `[{"status":{"state":"running"},"configuration":{"id":"web.demo.opossum","image":{"reference":"nginx:latest"},"labels":{"opossum.project":"demo"},"dns":{"domain":"opossum"}}}]`
	got := replayShim(t, real, 0).List()
	if len(got) != 1 || got[0].Name != "web.demo.opossum" || got[0].State != "running" || got[0].Labels["opossum.project"] != "demo" {
		t.Errorf("List of real ls json = %#v", got)
	}
}

func TestVolumeExistsParsesRealTable(t *testing.T) {
	// Real `container volume ls` is a table: a header row plus NAME/TYPE/DRIVER/OPTIONS
	// columns. VolumeExists must find a volume by its first column and ignore the rest.
	real := "NAME       TYPE       DRIVER  OPTIONS\n" +
		"demo_data  named      local   \n" +
		"anon-xyz   anonymous  local   \n"
	rt := replayShim(t, real, 0)
	if !rt.VolumeExists("demo_data") {
		t.Error("should find demo_data in the real table output")
	}
	if rt.VolumeExists("missing") {
		t.Error("should not report an unlisted volume as existing")
	}
}

// Pin the argv of the previously-uncovered helper commands so a regression in
// the subcommand/flags (e.g. `image delete` losing --force, or cp swapping args)
// is caught.
func TestRuntimeCommandArgv(t *testing.T) {
	cases := []struct {
		name, want string
		call       func(*Runtime)
	}{
		{"ImageExists", "image inspect nginx:1", func(r *Runtime) { r.ImageExists("nginx:1") }},
		{"DeleteImage", "image delete --force nginx:1", func(r *Runtime) { r.DeleteImage("nginx:1") }},
		{"Copy", "cp /host/f web.demo.opossum:/f", func(r *Runtime) { _ = r.Copy("/host/f", "web.demo.opossum:/f") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rt, read := loggingShim(t)
			c.call(rt)
			lines := read()
			if len(lines) == 0 || lines[len(lines)-1] != c.want {
				t.Errorf("%s argv = %v, want %q", c.name, lines, c.want)
			}
		})
	}
}

// SeedVolume mounts the named volume and runs a copy inside a throwaway
// container; pin the mount and image so the seed can't silently target nothing.
func TestSeedVolumeArgv(t *testing.T) {
	rt, read := loggingShim(t)
	rt.SeedVolume("demo_data", "img:1", "/src")
	lines := read()
	if len(lines) == 0 {
		t.Fatal("SeedVolume issued no command")
	}
	line := lines[len(lines)-1]
	if !strings.HasPrefix(line, "run --rm --user 0 --entrypoint sh -v demo_data:") || !strings.Contains(line, "img:1 -c") {
		t.Errorf("SeedVolume argv = %q, want a `run --rm --user 0 --entrypoint sh -v demo_data:… img:1 -c …`", line)
	}
	// Named, so an interrupted seed can be stopped and removed by name (--rm does
	// nothing for a run killed from outside).
	if !strings.Contains(line, " --name "+SeedContainerName("demo_data")+" ") {
		t.Errorf("SeedVolume argv = %q, want the throwaway named %q", line, SeedContainerName("demo_data"))
	}
	// And a stale one of that name — left by a kill the take-back never saw —
	// is cleared right before, or it would refuse this run's name.
	if len(lines) < 2 || lines[len(lines)-2] != "delete --force "+SeedContainerName("demo_data") {
		t.Errorf("SeedVolume should clear a stale %q right before the run, got %q", SeedContainerName("demo_data"), lines)
	}
	// The `--user 0` in that prefix is the load-bearing part: a fresh volume's root
	// is 0:0/755, so an image with a non-root USER cannot write into it and the copy
	// moves nothing at all. What that looks like from the outside is covered where
	// the shim can act on it (TestSeedsWithRootSoANonRootImageCanFillTheVolume).
}

// What these pin is the wiring, not the quoting: that the entry points still hand
// the shell what the helpers build.
//
// The helpers themselves are pinned by the tests below, which run them under a
// real `sh` — but every one of those keeps passing when a caller stops calling
// them. Inlining the old, vulnerable script straight back into SeedVolume left
// the entire suite green, which is the same shape of hole this change was written
// to close: a guard that only holds while the caller keeps calling.
func TestTheEntryPointsHandTheShellWhatTheHelpersBuild(t *testing.T) {
	// VolumeEntries keeps its mount point as a local constant, so the want side
	// repeats it here rather than importing it.
	const lookAt = "/__opossum_look__"
	for _, c := range []struct {
		name string
		call func(*Runtime)
		want string
	}{
		{"SeedVolume", func(r *Runtime) { r.SeedVolume("demo_data", "img:1", "/src") }, seedScript("/src", seedMountPoint)},
		{"PrepareVolume", func(r *Runtime) { r.PrepareVolume("demo_data", "img:1") }, prepareScript(seedMountPoint)},
		{"VolumeEntries", func(r *Runtime) { r.VolumeEntries("demo_pgdata", "img:1") }, lookScript(lookAt)},
	} {
		t.Run(c.name, func(t *testing.T) {
			rt, read := loggingShim(t)
			c.call(rt)
			lines := read()
			if len(lines) == 0 {
				t.Fatal("no command was issued at all")
			}
			if got := scriptOf(t, lines[len(lines)-1]); got != c.want {
				t.Errorf("the shell was handed\n  %q\nbut the helper builds\n  %q", got, c.want)
			}
		})
	}
}

// The same guard in its strongest form: take what SeedVolume actually handed the
// shell and run it. A caller that stops quoting doesn't merely differ from the
// helper — it executes the path, which is the thing being prevented.
func TestWhatSeedVolumeHandsTheShellDoesNotRunThePath(t *testing.T) {
	root := t.TempDir()
	rt, read := loggingShim(t)
	rt.SeedVolume("demo_data", "img:1", "/app/$(touch ran)")
	lines := read()
	if len(lines) == 0 {
		t.Fatal("SeedVolume issued no command")
	}
	cmd := exec.Command("/bin/sh", "-c", scriptOf(t, lines[len(lines)-1]))
	cmd.Dir = root
	// The seed can't do anything here — there is no such source path — so only the
	// substitution is under test; the script's own exit status is not.
	cmd.Run()
	if _, err := os.Stat(filepath.Join(root, "ran")); err == nil {
		t.Error("the path SeedVolume passed was executed, not read")
	}
}

// scriptOf is the `-c` argument (to the `sh` entrypoint) out of a logged argv
// line. The script is the last argument, so everything after the flag is it,
// spaces and all.
func scriptOf(t *testing.T, line string) string {
	t.Helper()
	const sep = " -c "
	i := strings.Index(line, sep)
	if i < 0 {
		t.Fatalf("no `-c` in the logged command: %q", line)
	}
	return line[i+len(sep):]
}

// The seed script is opossum's own program, so run it under a real `sh` rather
// than only reading it. (The interpreter that matters at runtime is the image's;
// what is pinned here is the error handling opossum wrote around the copy.)
func TestSeedScriptIsQuietWhenTheImageLacksThePath(t *testing.T) {
	dst := t.TempDir()
	// No src directory at all: the ordinary case for a volume mounted at a path
	// the image doesn't ship. It must succeed and say nothing.
	out, err := exec.Command("/bin/sh", "-c", seedScript(filepath.Join(t.TempDir(), "absent"), dst)).CombinedOutput()
	if err != nil {
		t.Errorf("a missing source path made the seed fail: %v (%s)", err, out)
	}
	if len(out) > 0 {
		t.Errorf("a missing source path was not silent: %q", out)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Errorf("nothing should have been copied, found %d entries", len(ents))
	}
}

// The look mounts the volume read-only and runs as root. `:ro` is the load-bearing
// half: it is what makes "opossum reads a volume it did not create" a claim the
// runtime enforces rather than one this code merely intends.
//
// Pinned on the argv, which is unusual here — elsewhere these evals prefer to
// assert the effect. There is no effect to assert: the fake shim has no
// filesystem to refuse a write on, so nothing below this line can tell a
// read-only mount from a writable one. The argv is the last place the difference
// is visible, so it is asserted there and stated plainly rather than left to a
// test that would pass either way.
func TestVolumeEntriesMountsTheVolumeReadOnly(t *testing.T) {
	rt, read := loggingShim(t)
	rt.VolumeEntries("demo_pgdata", "postgres:16")
	lines := read()
	if len(lines) == 0 {
		t.Fatal("VolumeEntries issued no command")
	}
	line := lines[len(lines)-1]
	if !strings.Contains(line, "demo_pgdata:/__opossum_look__:ro") {
		t.Errorf("the look must mount the volume read-only, got: %q", line)
	}
	if !strings.Contains(line, "--user 0") {
		t.Errorf("the look must run as root or it cannot read a 0:0 volume, got: %q", line)
	}
}

// The seed, the prepare and the look all run a script in an image opossum did not
// write. The shell has to be the entrypoint: left as arguments, an image whose
// ENTRYPOINT does not run them starts its own service as root and the run never
// ends (a php-fpm and nginx image measured so on container 1.5.0).
func TestTheThrowawayRunsItsScriptAsTheEntrypoint(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(rt *Runtime)
	}{
		{"seed", func(rt *Runtime) { rt.SeedVolume("demo_data", "img:1", "/src") }},
		{"prepare", func(rt *Runtime) { _ = rt.PrepareVolume("demo_data", "img:1") }},
		{"look", func(rt *Runtime) { _, _ = rt.VolumeEntries("demo_data", "img:1") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt, read := loggingShim(t)
			tc.do(rt)
			lines := read()
			line := lines[len(lines)-1]
			if !strings.Contains(line, " --entrypoint sh ") {
				t.Errorf("the shell must be set as the entrypoint, got: %q", line)
			}
			i, j := strings.Index(line, " --entrypoint sh "), strings.Index(line, " img:1 -c ")
			if i < 0 || j < 0 || i > j {
				t.Errorf("the entrypoint comes before the image, and the image is followed by -c <script>, got: %q", line)
			}
		})
	}
}

// VolumeEntries reads what a volume holds. The runtime writes its own progress to
// stderr while doing it, so this pins that the listing is read from stdout alone —
// folding the streams together would have opossum reading `[1/6] Fetching image`
// as the volume's contents, and deciding about someone's data on that.
func TestVolumeEntriesReadsTheListingAndNotTheProgress(t *testing.T) {
	shim := filepath.Join(t.TempDir(), "c.sh")
	body := "#!/bin/sh\n" +
		"echo '[1/6] Fetching image [0s]' >&2\n" +
		"echo '[6/6] Starting container [0s]' >&2\n" +
		// The name with a space is what forces the listing to be read a line at a
		// time: split on whitespace, "my data" becomes two entries and an empty
		// volume becomes indistinguishable from one holding a file called " ".
		"printf '.\\n..\\nlost+found\\nPG_VERSION\\nmy data\\n'\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := (&Runtime{Bin: shim}).VolumeEntries("demo_pgdata", "postgres:16")
	if err != nil {
		t.Fatalf("VolumeEntries: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"lost+found", "PG_VERSION", "my data"}) {
		t.Errorf("entries = %q, want exactly the volume's own three (`.` and `..` dropped, progress not read, one name kept whole)", got)
	}
}

// A read that failed is not an empty volume. Returning nil with no error would let
// a caller conclude "nothing in it" from a container that never ran.
func TestVolumeEntriesReportsAFailedLook(t *testing.T) {
	shim := filepath.Join(t.TempDir(), "c.sh")
	body := "#!/bin/sh\necho 'Error: failed to find target executable sh' >&2\nexit 1\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := (&Runtime{Bin: shim}).VolumeEntries("demo_pgdata", "distroless")
	if err == nil {
		t.Fatalf("a look that could not run must not read as an empty volume (got %q)", got)
	}
	if !strings.Contains(err.Error(), "failed to find target executable sh") {
		t.Errorf("the error should carry what the runtime said, got: %v", err)
	}
}

// Apple `container` gives each volume its own ext4 filesystem, so a fresh volume
// arrives holding `lost+found` where docker's arrives empty. Removing it is what
// makes a plain `pgdata:/var/lib/postgresql/data` work: initdb refuses a data
// directory that isn't empty, and names that directory as the reason.
func TestSeedScriptClearsLostFoundSoTheVolumeStartsEmpty(t *testing.T) {
	dst := t.TempDir()
	if err := os.Mkdir(filepath.Join(dst, "lost+found"), 0o700); err != nil {
		t.Fatal(err)
	}
	// No source path: the removal has to happen on its own, not as a side effect of
	// copying. A volume mounted at a path the image doesn't ship still has to come
	// up empty.
	out, err := exec.Command("/bin/sh", "-c", seedScript(filepath.Join(t.TempDir(), "absent"), dst)).CombinedOutput()
	if err != nil {
		t.Errorf("the seed failed: %v (%s)", err, out)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Errorf("the volume should start empty, found %v", ents)
	}
	if len(out) > 0 {
		t.Errorf("removing it is not news: %q", out)
	}
}

// `rmdir`, not `rm -rf`: it can only take an empty directory. If `lost+found` ever
// holds files an fsck recovered, they stay — a step meant to make a volume look
// like docker's must not be able to destroy what it finds there.
func TestSeedScriptLeavesALostFoundThatHoldsSomething(t *testing.T) {
	dst := t.TempDir()
	lf := filepath.Join(dst, "lost+found")
	if err := os.Mkdir(lf, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lf, "#12345"), []byte("recovered"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("/bin/sh", "-c", seedScript(filepath.Join(t.TempDir(), "absent"), dst)).CombinedOutput()
	if err != nil {
		t.Errorf("a lost+found it cannot remove is not an error: %v (%s)", err, out)
	}
	if _, err := os.Stat(filepath.Join(lf, "#12345")); err != nil {
		t.Errorf("a recovered file was destroyed: %v", err)
	}
}

func TestSeedScriptReportsACopyItCannotMake(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: an unwritable directory is still writable")
	}
	src, dst := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The destination stands in for a fresh volume the copying user cannot write —
	// exactly what a non-root image meets. The failure must reach the exit code:
	// an earlier `2>/dev/null || true` threw away the message and the status
	// together, which is how a volume that received nothing was reported as filled.
	//
	// `cp -a src/. dst/` also applies src's own mode to dst, so this leans on the
	// copy setting that after moving the contents rather than before. BSD `cp` does
	// (this passes on macOS) and so does GNU `cp` (this passes on CI, which is
	// ubuntu). If some `cp` ever ordered it the other way the copy would succeed and
	// this would fail loudly — it cannot pass vacuously — so read a failure here as
	// a question about the test before assuming it is about the script.
	if err := os.Chmod(dst, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dst, 0o755) })
	out, err := exec.Command("/bin/sh", "-c", seedScript(src, dst)).CombinedOutput()
	if err == nil {
		t.Errorf("a copy that could not write anything exited 0 (%s)", out)
	}
	if len(out) == 0 {
		t.Error("the failure was silent; the caller has nothing to report")
	}
}

// The paths in these scripts come from the compose file, and they are pasted into
// a program a shell will run. `shellQuote` is the whole of what stands between the
// two, so it is checked against a real shell rather than by reading it: whatever
// goes in must come back out byte for byte.
func TestShellQuoteSurvivesARoundTripThroughARealShell(t *testing.T) {
	for _, s := range []string{
		"/app/node_modules",
		"", // an empty argument still has to stay one argument
		"it's",
		`'`,
		`''`,
		"$(id)",
		"`id`",
		"$HOME",
		`a"b`,
		`back\slash`,
		"two words",
		"semi;colon",
		"pipe|and&more",
		"glob*?[a-z]",
		"~root",
		"new\nline",
		"tab\there",
		"日本語",
	} {
		t.Run(fmt.Sprintf("%q", s), func(t *testing.T) {
			// printf %s, not echo: echo mangles backslashes on some shells, which
			// would make this test about echo.
			out, err := exec.Command("/bin/sh", "-c", "printf %s "+shellQuote(s)).Output()
			if err != nil {
				t.Fatalf("sh could not run the quoted string: %v", err)
			}
			if string(out) != s {
				t.Errorf("round trip changed the string: %q came back as %q", s, out)
			}
		})
	}
}

// A path is a path. A mount target the compose file spells `data:/app/$(id)` used
// to reach the seeding script through `%q`, which quotes the way Go does — with
// double quotes, where a shell still runs command substitutions. This is the
// direct evidence that it no longer executes: the substitution would leave a file
// behind, and there must be no file.
func TestSeedScriptDoesNotRunWhatIsWrittenInThePath(t *testing.T) {
	root := t.TempDir()
	// Relative, so the whole payload fits in a single path component; the script
	// runs with root as its working directory, which is where the file would land.
	for i, name := range []string{"$(touch ran0)", "`touch ran1`", "$(touch ran2)'; touch ran3; :'"} {
		t.Run(name, func(t *testing.T) {
			marker := filepath.Join(root, fmt.Sprintf("ran%d", i))
			src := filepath.Join(root, name)
			if err := os.Mkdir(src, 0o755); err != nil {
				t.Fatal(err)
			}
			// An inert destination, named rather than taken from t.TempDir(): Go
			// builds that name out of the subtest's, which leaves `$(` and `)`
			// intact — so the destination would silently carry a payload of its
			// own, and a failure here would name the source as the culprit while
			// the real one was the other end. The destination is covered
			// deliberately in TestSeedScriptCopiesFromAPathWithShellCharactersInIt.
			dst := filepath.Join(root, fmt.Sprintf("dst%d", i))
			if err := os.Mkdir(dst, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("/bin/sh", "-c", seedScript(src, dst))
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("seeding from %q failed: %v (%s)", name, err, out)
			}
			if _, err := os.Stat(marker); err == nil {
				t.Errorf("the path %q was executed, not read: it created %s", name, marker)
			}
		})
	}
	// The third case also tries to break out of the quoting and run a second
	// command; that one names its own marker.
	if _, err := os.Stat(filepath.Join(root, "ran3")); err == nil {
		t.Error("a path closing the quote ran a command of its own")
	}
}

// Not executing the path is half of it; the other half is that seeding still
// works for such a path. A quote that escaped everything into oblivion would pass
// the test above and copy nothing — the failure mode seeding already had once,
// where a volume silently came up empty.
func TestSeedScriptCopiesFromAPathWithShellCharactersInIt(t *testing.T) {
	for _, name := range []string{"$(id)", "it's", "a b", `a"b`, "semi;colon", "star*"} {
		t.Run(name, func(t *testing.T) {
			// Both ends carry a payload. The destination is opossum's own constant
			// mount point today, so nothing else in these evals would notice it going
			// unquoted — and a guard that only holds while a constant stays boring is
			// not a guard.
			//
			// It carries a substitution as well as a space, because the two ways this
			// can be got wrong fail on different characters: no quoting at all breaks
			// on the space, while Go's quoting keeps spaces perfectly and only lets
			// `$` and backticks through. A destination with a space alone would miss
			// the second — which is the shape that was actually here.
			src := filepath.Join(t.TempDir(), name)
			dst := filepath.Join(t.TempDir(), "to $(id) "+name)
			if err := os.Mkdir(src, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(dst, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "f"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("/bin/sh", "-c", seedScript(src, dst)).CombinedOutput()
			if err != nil {
				t.Fatalf("seeding from %q failed: %v (%s)", name, err, out)
			}
			if _, err := os.Stat(filepath.Join(dst, "f")); err != nil {
				// `[ -d ]` saw a different string than the one on disk, so opossum
				// decided the image doesn't ship the path and stayed quiet.
				t.Errorf("nothing was copied out of %q: %v", name, err)
			}
		})
	}
}

// The look is the third place a path reaches a shell, and the one that decides
// whether opossum warns about someone's existing data.
//
// What this pins is that the listing comes back from the path it was given. It is
// not a demonstration of the worse failure — a look that exits 0 while listing
// something else, which VolumeEntries would read as the volume's contents — and
// it cannot be: the path is a constant inside VolumeEntries, so no test can hand
// it one that misaddresses. Broken quoting reaches here as a failed `ls`, which
// VolumeEntries reports as unknown rather than as empty.
func TestLookScriptListsAPathWithShellCharactersInIt(t *testing.T) {
	root := t.TempDir()
	at := filepath.Join(root, "look $(touch ran) 'x'")
	if err := os.Mkdir(at, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(at, "PG_VERSION"), []byte("16\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", lookScript(at))
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("the look failed: %v", err)
	}
	if !strings.Contains(string(out), "PG_VERSION") {
		t.Errorf("the look read a different path than the one it was given: %q", out)
	}
	if _, err := os.Stat(filepath.Join(root, "ran")); err == nil {
		t.Error("the mount point was executed, not read")
	}
}

// A mount target that starts with `-` is a path, not an option — and nothing
// upstream disagrees: docker's parser passes `data:-rf` through with the target
// intact, and Apple `container` mounts it and runs the container. It reaches
// opossum as the seed's source, and `cp` read it as flags: exit 64, nothing
// copied, and the volume came up empty behind a warning.
//
// Relative names, run from a working directory, because that is the shape the
// path actually has: a target of `-rf` is what reaches the script, not a
// `/…/-rf`. An absolute path can never start with a `-`, so an eval built on
// t.TempDir() would be testing something that cannot happen.
func TestSeedCopiesFromAPathThatLooksLikeAnOption(t *testing.T) {
	for _, name := range []string{"-rf", "-a", "--help", "-"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name, "f"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			// An ordinary destination: this is the volume's mount point, which opossum
			// names itself and which no compose file can influence.
			dst := filepath.Join(root, "seed")
			if err := os.Mkdir(dst, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("/bin/sh", "-c", seedScript(name, dst))
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("seeding from %q failed: %v (%s)", name, err, out)
			}
			if _, err := os.Stat(filepath.Join(dst, "f")); err != nil {
				t.Errorf("nothing was copied out of %q: %v", name, err)
			}
		})
	}
}

// The other two scripts take opossum's own mount point, so no compose file can
// hand them a `-`-leading path and there is no bug here to fix today. What this
// pins is the contract for the day that argument stops being a constant — the
// same reason they are shell-quoted, which is also worth nothing while the
// argument is `/__opossum_seed__`.
//
// Kept separate from the eval above, and named for what it is, so that the two
// are not read as equal evidence: only that one covers something a compose file
// can actually cause.
func TestPrepareAndLookWouldSurviveAnOptionLikeMountPoint(t *testing.T) {
	for _, at := range []string{"-rf", "-a", "--help", "-"} {
		t.Run(at, func(t *testing.T) {
			root := t.TempDir()
			// lost+found belongs to the volume being prepared — the destination —
			// which is what `at` stands for here.
			if err := os.MkdirAll(filepath.Join(root, at, "lost+found"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, at, "PG_VERSION"), []byte("16\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			run := func(script string) (string, error) {
				cmd := exec.Command("/bin/sh", "-c", script)
				cmd.Dir = root
				out, err := cmd.CombinedOutput()
				return string(out), err
			}

			if out, err := run(prepareScript(at)); err != nil {
				t.Errorf("prepare failed on %q: %v (%s)", at, err, out)
			}
			if _, err := os.Stat(filepath.Join(root, at, "lost+found")); err == nil {
				t.Errorf("lost+found survived: the mount point %q was read as an option", at)
			}
			out, err := run(lookScript(at))
			if err != nil {
				t.Errorf("the look failed on %q: %v (%s)", at, err, out)
			}
			if !strings.Contains(out, "PG_VERSION") {
				t.Errorf("the look read a different path than %q: %q", at, out)
			}
		})
	}
}

// prepareScript builds the same kind of path and is the one that runs against
// every nocopy volume, so it gets the same treatment. Its argument is a constant
// today; the quoting is what keeps that from being the reason it is safe.
func TestPrepareScriptQuotesTheDirectoryItRemoves(t *testing.T) {
	root := t.TempDir()
	dst := filepath.Join(root, "$(touch ran)")
	if err := os.MkdirAll(filepath.Join(dst, "lost+found"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", prepareScript(dst))
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prepare failed: %v (%s)", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "ran")); err == nil {
		t.Error("the mount point was executed, not read")
	}
	if _, err := os.Stat(filepath.Join(dst, "lost+found")); err == nil {
		t.Error("lost+found was left behind: the quoted path never matched the real one")
	}
}

func TestInspect(t *testing.T) {
	// Real shape: state under status.state, interface IP under status.networks,
	// published ports under configuration.publishedPorts, labels under
	// configuration.labels.
	js := `[{"status":{"state":"running","networks":[
		{"network":"demo-net","ipv4Address":"192.168.66.4/24","ipv4Gateway":"192.168.66.1"}]},
		"configuration":{"labels":{"opossum.project":"demo"},
		"publishedPorts":[{"containerPort":8080,"hostAddress":"0.0.0.0","hostPort":8080,"proto":"tcp"}]}}]`
	info := inspectShim(t, js).Inspect("web")
	if !info.Exists || info.State != "running" {
		t.Errorf("Exists/State = %v/%q, want true/running", info.Exists, info.State)
	}
	if info.IP != "192.168.66.4" {
		t.Errorf("IP = %q, want 192.168.66.4", info.IP)
	}
	if info.Labels["opossum.project"] != "demo" {
		t.Errorf("Labels = %v", info.Labels)
	}
	if len(info.Ports) != 1 || info.Ports[0] != (PortMapping{HostAddress: "0.0.0.0", HostPort: 8080, ContainerPort: 8080, Proto: "tcp"}) {
		t.Errorf("Ports = %#v", info.Ports)
	}

	// A missing container is not found (inspect exits non-zero) — and that is
	// known, not unknown.
	if info := replayShim(t, "Error: container not found: ghost", 1).Inspect("ghost"); info.Exists || info.Unknown {
		t.Errorf("missing container should be Exists=false and known, got %#v", info)
	}
	// A CLI that failed for any other reason (the real wording of a stopped
	// apiserver, see testdata/real-cli-output.md) is neither present nor gone.
	if info := replayShim(t, "Error: apiserver is not running and not registered with launchd", 1).Inspect("web"); !info.Unknown || info.Exists {
		t.Errorf("a failed CLI should be Unknown, got %#v", info)
	}
	// An answer that cannot be read is unknown too: an empty array, and text
	// that is not JSON at all.
	for _, out := range []string{"[]", "not json"} {
		if info := replayShim(t, out, 0).Inspect("web"); !info.Unknown || info.Exists {
			t.Errorf("an unreadable answer %q should be Unknown, got %#v", out, info)
		}
	}
}

func TestInspectLabel(t *testing.T) {
	// Real inspect shape: labels live under configuration.labels (see
	// testdata/real-cli-output.md).
	js := `[{"status":{"state":"running","networks":[]},"configuration":{"labels":{"opossum.project":"demo"}}}]`
	if v, ok := inspectShim(t, js).InspectLabel("db.opossum", "opossum.project"); !ok || v != "demo" {
		t.Errorf("InspectLabel = (%q, %v), want (\"demo\", true)", v, ok)
	}
	// Present but unlabeled: exists true, value empty.
	if v, ok := inspectShim(t, `[{"configuration":{"labels":{}}}]`).InspectLabel("x", "opossum.project"); !ok || v != "" {
		t.Errorf("unlabeled InspectLabel = (%q, %v), want (\"\", true)", v, ok)
	}
	// Missing container: inspect exits non-zero -> not exists.
	if v, ok := replayShim(t, "Error: container not found: ghost", 1).InspectLabel("ghost", "opossum.project"); ok || v != "" {
		t.Errorf("missing-container InspectLabel = (%q, %v), want (\"\", false)", v, ok)
	}
}

func TestRunWithEntrypoint(t *testing.T) {
	rt, read := loggingShim(t)
	// `container run --entrypoint` takes only the executable; the rest of the
	// entrypoint goes positional (before the command) so the container runs
	// entrypoint ++ command = /app/run --serve web -c cfg.
	err := rt.Run(RunOptions{
		Name:       "web.demo.opossum",
		Image:      "web:latest",
		Entrypoint: []string{"/app/run", "--serve", "web"},
		Command:    []string{"-c", "cfg"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := lastLine(t, read)
	want := "run --name web.demo.opossum --entrypoint=/app/run web:latest --serve web -c cfg"
	if got != want {
		t.Errorf("entrypoint argv mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestRunForwardsSSHAgent(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Run(RunOptions{Name: "agent", Image: "alpine", SSH: true}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := lastLine(t, read), "run --ssh --name agent alpine"; got != want {
		t.Errorf("SSH argv mismatch\n got: %s\nwant: %s", got, want)
	}
	// Unset SSH must not emit the flag.
	rt2, read2 := loggingShim(t)
	if err := rt2.Run(RunOptions{Name: "plain", Image: "alpine"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := lastLine(t, read2); strings.Contains(got, "--ssh") {
		t.Errorf("--ssh should not appear when SSH is unset: %s", got)
	}
}

func TestRunOmitsDetachAndDNSWhenUnset(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Run(RunOptions{Name: "solo", Image: "busybox", Networks: []string{"demo-net"}, Detach: false}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := lastLine(t, read)
	if want := "run --name solo --network=demo-net busybox"; got != want {
		t.Errorf("Run (no detach/dns) mismatch\n got: %s\nwant: %s", got, want)
	}
	if strings.Contains(got, "-d ") || strings.Contains(got, "--dns") {
		t.Errorf("unexpected -d/--dns flag: %s", got)
	}
}

func TestBuildAssemblesArgv(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Build(BuildOptions{
		Tag:        "demo-api:latest",
		Context:    "/ctx",
		Dockerfile: "Dockerfile.api",
		Args:       []string{"VERSION=1", "MODE=prod"},
	}); err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := lastLine(t, read)
	want := "build --progress plain -t demo-api:latest -f Dockerfile.api --build-arg=VERSION=1 --build-arg=MODE=prod /ctx"
	if got != want {
		t.Errorf("Build argv mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestBuildTargetArgv(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Build(BuildOptions{Tag: "app:latest", Context: "/ctx", Target: "builder"}); err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := lastLine(t, read); got != "build --progress plain -t app:latest --target=builder /ctx" {
		t.Errorf("Build --target argv = %q", got)
	}
}

// The platform the image is built for reaches `container build` as `--platform`,
// written as given; none is given when none is asked for (TestBuildTargetArgv).
func TestBuildPlatformArgv(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Build(BuildOptions{Tag: "app:latest", Context: "/ctx", Platform: "linux/amd64", Target: "builder"}); err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got, want := lastLine(t, read), "build --progress plain -t app:latest --platform=linux/amd64 --target=builder /ctx"; got != want {
		t.Errorf("Build --platform argv = %q, want %q", got, want)
	}
}

// A value that starts with `-` is one argument with its flag, as `--user=`, `--env=` and the other
// flags are written (#996): given apart, `container` reads it as a flag and answers `Missing value
// for '--label <label>'` (rc 64, measured on 1.5.0) — for a network label, a build target and a
// build argument alike (#1423). Joined, a label key it dislikes reaches its own refusal
// (`invalid_label_key_content`), and the builder's own parser reads the others.
func TestAValueThatStartsWithADashIsJoinedToItsFlag(t *testing.T) {
	t.Run("a network label", func(t *testing.T) {
		rt, read := loggingShim(t)
		if _, err := rt.EnsureNetworkLabeled("demo-net", false, []string{"-x=1", "b=2"}, NetworkSubnets{}); err != nil {
			t.Fatalf("EnsureNetworkLabeled: %v", err)
		}
		var create string
		for _, l := range read() {
			if strings.HasPrefix(l, "network create ") {
				create = l
			}
		}
		if want := "network create --label=-x=1 --label=b=2 demo-net"; create != want {
			t.Errorf("network create argv = %q, want %q", create, want)
		}
	})
	t.Run("a build target", func(t *testing.T) {
		rt, read := loggingShim(t)
		if err := rt.Build(BuildOptions{Tag: "app:latest", Context: "/ctx", Target: "-x"}); err != nil {
			t.Fatalf("Build: %v", err)
		}
		if got, want := lastLine(t, read), "build --progress plain -t app:latest --target=-x /ctx"; got != want {
			t.Errorf("build argv = %q, want %q", got, want)
		}
	})
	t.Run("a build platform", func(t *testing.T) {
		rt, read := loggingShim(t)
		if err := rt.Build(BuildOptions{Tag: "app:latest", Context: "/ctx", Platform: "-x"}); err != nil {
			t.Fatalf("Build: %v", err)
		}
		if got, want := lastLine(t, read), "build --progress plain -t app:latest --platform=-x /ctx"; got != want {
			t.Errorf("build argv = %q, want %q", got, want)
		}
	})
	t.Run("a build argument", func(t *testing.T) {
		rt, read := loggingShim(t)
		if err := rt.Build(BuildOptions{Tag: "app:latest", Context: "/ctx", Args: []string{"-X=1", "B=2"}}); err != nil {
			t.Fatalf("Build: %v", err)
		}
		if got, want := lastLine(t, read), "build --progress plain -t app:latest --build-arg=-X=1 --build-arg=B=2 /ctx"; got != want {
			t.Errorf("build argv = %q, want %q", got, want)
		}
	})
}

func TestBuildDefaultsContextToDot(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Build(BuildOptions{Tag: "x:latest"}); err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := lastLine(t, read); got != "build --progress plain -t x:latest ." {
		t.Errorf("Build with empty context = %q, want trailing '.'", got)
	}
}

// A hung probe must not block forever: Exec with a timeout returns an error
// promptly instead of waiting for the (here, 10s-sleeping) command.
func TestExecTimesOut(t *testing.T) {
	shim := filepath.Join(t.TempDir(), "container.sh")
	if err := os.WriteFile(shim, []byte("#!/bin/sh\nsleep 10\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := &Runtime{Bin: shim}
	start := time.Now()
	err := r.Exec("web", []string{"true"}, 200*time.Millisecond)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected a timeout error for a hung probe")
	}
	if elapsed > 3*time.Second {
		t.Errorf("Exec should return near the timeout, took %s", elapsed)
	}
}

func TestExecStopDeleteArgv(t *testing.T) {
	rt, read := loggingShim(t)
	if err := rt.Exec("db.opossum", []string{"pg_isready", "-U", "postgres"}, 0); err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if got := lastLine(t, read); got != "exec db.opossum pg_isready -U postgres" {
		t.Errorf("Exec argv = %q", got)
	}

	rt.Stop("db.opossum")
	if got := lastLine(t, read); got != "stop db.opossum" {
		t.Errorf("Stop argv = %q", got)
	}

	rt.Delete("db.opossum")
	if got := lastLine(t, read); got != "delete --force db.opossum" {
		t.Errorf("Delete argv = %q", got)
	}

	if err := rt.Start("db.opossum"); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if got := lastLine(t, read); got != "start db.opossum" {
		t.Errorf("Start argv = %q", got)
	}
}

func TestExecStreamArgv(t *testing.T) {
	rt, read := loggingShim(t)

	if err := rt.ExecStream("web.opossum", []string{"ls", "-la"}, ExecOptions{}); err != nil {
		t.Fatalf("ExecStream: %v", err)
	}
	if got := lastLine(t, read); got != "exec web.opossum ls -la" {
		t.Errorf("plain ExecStream argv = %q", got)
	}

	if err := rt.ExecStream("web.opossum", []string{"sh"}, ExecOptions{Interactive: true, TTY: true}); err != nil {
		t.Fatalf("ExecStream: %v", err)
	}
	if got := lastLine(t, read); got != "exec -i -t web.opossum sh" {
		t.Errorf("interactive ExecStream argv = %q", got)
	}
}

func TestStartSurfacesError(t *testing.T) {
	// A non-existent container makes `container start` fail; Start returns it.
	if err := replayShim(t, "Error: container not found: ghost", 1).Start("ghost"); err == nil {
		t.Error("Start should surface an error when the container is missing")
	}
}

func TestLogsArgv(t *testing.T) {
	rt, read := loggingShim(t)

	// Plain: just the container id.
	if err := rt.Logs("web.opossum", LogsOptions{}); err != nil {
		t.Fatalf("Logs: %v", err)
	}
	if got := lastLine(t, read); got != "logs web.opossum" {
		t.Errorf("plain Logs argv = %q", got)
	}

	// Follow + tail assemble -f and -n before the id, matching the real CLI.
	if err := rt.Logs("web.opossum", LogsOptions{Follow: true, Tail: 20}); err != nil {
		t.Fatalf("Logs: %v", err)
	}
	if got := lastLine(t, read); got != "logs -f -n 20 web.opossum" {
		t.Errorf("follow+tail Logs argv = %q", got)
	}

	// Tail alone (no follow).
	if err := rt.Logs("db.opossum", LogsOptions{Tail: 5}); err != nil {
		t.Fatalf("Logs: %v", err)
	}
	if got := lastLine(t, read); got != "logs -n 5 db.opossum" {
		t.Errorf("tail-only Logs argv = %q", got)
	}
}

func TestPullAndKillArgv(t *testing.T) {
	rt, read := loggingShim(t)

	if err := rt.Pull("postgres:16"); err != nil {
		t.Fatalf("Pull: %v", err)
	}
	if got := lastLine(t, read); got != "image pull postgres:16" {
		t.Errorf("Pull argv = %q", got)
	}

	rt.Kill("web.opossum", "") // default signal -> no -s
	if got := lastLine(t, read); got != "kill web.opossum" {
		t.Errorf("Kill (default) argv = %q", got)
	}

	rt.Kill("web.opossum", "TERM")
	if got := lastLine(t, read); got != "kill -s TERM web.opossum" {
		t.Errorf("Kill (signal) argv = %q", got)
	}
}

func TestDeleteVolumeArgv(t *testing.T) {
	rt, read := loggingShim(t)
	rt.DeleteVolume("pgdata")
	if got := lastLine(t, read); got != "volume delete pgdata" {
		t.Errorf("DeleteVolume argv = %q", got)
	}
}

func TestEnsureAndDeleteNetworkArgv(t *testing.T) {
	rt, read := loggingShim(t)
	if _, err := rt.EnsureNetwork("demo-net", false); err != nil {
		t.Fatalf("EnsureNetwork: %v", err)
	}
	if got := lastLine(t, read); got != "network create demo-net" {
		t.Errorf("EnsureNetwork argv = %q", got)
	}
	rt.DeleteNetwork("demo-net") // shim exits 0, so no warning path
	if got := lastLine(t, read); got != "network delete demo-net" {
		t.Errorf("DeleteNetwork argv = %q", got)
	}
}

// container 1.7.1 adds cpuUtilization to the report (measured 2026-11-08); a key
// opossum does not read must not cost it the ones it does.
func TestStatsSnapshotReadsThe171Report(t *testing.T) {
	const real171 = `[{"blockReadBytes":4759552,"blockWriteBytes":0,"cpuUsageUsec":2356,"cpuUtilization":0,"id":"web.demo.opossum","memoryLimitBytes":1073741824,"memoryUsageBytes":5120000,"networkRxBytes":20189,"networkTxBytes":602,"numProcesses":1}]`
	stats, err := replayShim(t, real171, 0).StatsSnapshot([]string{"web.demo.opossum"})
	if err != nil {
		t.Fatalf("StatsSnapshot: %v", err)
	}
	if len(stats) != 1 || stats[0].ID != "web.demo.opossum" || stats[0].MemoryUsageBytes != 5120000 || stats[0].CPUUsageUsec != 2356 {
		t.Errorf("the 1.7.1 report should read as it says: %+v", stats)
	}
}

func TestStatsSnapshotParses(t *testing.T) {
	js := `[{"id":"web.demo.opossum","memoryUsageBytes":49283072,"memoryLimitBytes":1073741824},` +
		`{"id":"db.demo.opossum","memoryUsageBytes":188743680,"memoryLimitBytes":1073741824}]`
	stats, err := replayShim(t, js, 0).StatsSnapshot([]string{"web.demo.opossum", "db.demo.opossum"})
	if err != nil {
		t.Fatalf("StatsSnapshot: %v", err)
	}
	if len(stats) != 2 || stats[0].ID != "web.demo.opossum" || stats[0].MemoryUsageBytes != 49283072 || stats[1].MemoryLimitBytes != 1073741824 {
		t.Errorf("parsed stats = %+v", stats)
	}
	// A runtime error surfaces (not silently empty).
	if _, err := replayShim(t, "boom", 1).StatsSnapshot(nil); err == nil {
		t.Error("StatsSnapshot should surface a runtime error")
	}
}

// ListVolumes reads the `volume ls` table. Two details decide whether its callers
// can trust it: the header row is not a volume, and a failure is not "there are
// none" — a caller looking for volumes a compose file no longer accounts for would
// otherwise report the word "NAME" as a leftover, or report a clean slate it never
// managed to check.
func TestListVolumes(t *testing.T) {
	real := "NAME\ndemo_data\ndemo_cache\n" // the shape `container volume ls` prints
	got := replayShim(t, real, 0).ListVolumes()
	want := []string{"demo_data", "demo_cache"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListVolumes() = %v, want %v — the header row is not a volume", got, want)
	}

	if got := replayShim(t, "boom\n", 1).ListVolumes(); got != nil {
		t.Errorf("a failed listing must report nothing rather than guess, got %v", got)
	}
}

func TestListVolumeRows(t *testing.T) {
	// The shape `container volume ls` prints (recorded from the real CLI): a
	// header, then NAME / TYPE / DRIVER / OPTIONS. The header is not a row, the
	// driver is the third column and not the second, and a short row keeps its
	// name with no driver rather than being dropped.
	real := "NAME                                  TYPE       DRIVER  OPTIONS\n" +
		"vz_tmp                                named      local\n" +
		"53f55c9f-57c1-40da-bebc-6ba37f66d917  anonymous  other\n" +
		"sized                                 named      local   size=1g\n" +
		"bare\n"
	got := replayShim(t, real, 0).ListVolumeRows()
	// The driver is the third column, not the last: a volume made with --opt
	// has a fourth.
	want := []VolumeRow{{Name: "vz_tmp", Driver: "local"}, {Name: "53f55c9f-57c1-40da-bebc-6ba37f66d917", Driver: "other"}, {Name: "sized", Driver: "local"}, {Name: "bare"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListVolumeRows() = %v, want %v", got, want)
	}
	if got := replayShim(t, "boom\n", 1).ListVolumeRows(); got != nil {
		t.Errorf("a failed listing must report nothing rather than guess, got %v", got)
	}
}

// A runtime error says what went wrong on its last line; the lines above it are
// progress. That is the whole rule — the reason is passed to the user as the
// runtime wrote it, nesting and all.
//
// An earlier version parsed Apple `container`'s wrappers off to shorten the
// warning. It was removed: unwrapping someone else's error format is a
// dependency that a bit of readability does not pay for, and the raw line is
// better evidence anyway.
func TestLastNonEmptyLine(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"[1/6] Fetching image\n[2/6] Starting\nError: boom", "Error: boom"},
		{"Error: no space left on device", "Error: no space left on device"},
		// Trailing blank lines are common in captured output and are not the reason.
		{"Error: boom\n\n  \n", "Error: boom"},
		{"", ""},
		{"   \n\n", ""},
	} {
		if got := lastNonEmptyLine(tc.in); got != tc.want {
			t.Errorf("lastNonEmptyLine(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// A stopped container still names the network it belongs to.
//
// Both lists come from the same real document (testdata/real-cli-output.md):
// the running one has attachments under status and the same network under
// configuration; the stopped one has an empty status and the network still under
// configuration. Reading the status side gives the right answer for the first
// and a silently wrong one for the second, which is why both are here — a
// fixture of running containers cannot tell the two readings apart.
func TestFidelityListReadsTheConfiguredNetworks(t *testing.T) {
	const running = `[{"configuration":{"id":"buildkit","labels":{"com.apple.container.plugin":"builder",` +
		`"com.apple.container.resource.role":"builder"},"image":{"reference":"ghcr.io/apple/container-builder-shim/builder:0.13.1"},` +
		`"networks":[{"network":"default","options":{"hostname":"buildkit"}}]},"status":{"networks":[{"hostname":"buildkit",` +
		`"ipv4Address":"192.168.69.23/24","ipv4Gateway":"192.168.69.1","ipv6Address":"fde4:16e7:4f31:e6b8:f0b9:c8ff:fe41:f702/64",` +
		`"macAddress":"f2:b9:c8:41:f7:02","network":"default","variant":"reserved"}],"startedDate":"2026-08-22T15:32:05Z","state":"running"}}]`
	got := replayShim(t, running, 0).List()
	if len(got) != 1 || len(got[0].Networks) != 1 || got[0].Networks[0] != "default" {
		t.Errorf("a running container's networks = %#v", got)
	}

	const stopped = `[{"configuration":{"id":"cache.proj.opossum","labels":{"opossum.config-hash":"995d24914399a4f7",` +
		`"opossum.project":"proj"},"image":{"reference":"docker.io/library/redis:7-alpine"},` +
		`"networks":[{"network":"proj-net","options":{"hostname":"cache.proj.opossum.","mtu":1280}}]},` +
		`"status":{"networks":[],"startedDate":"2026-08-23T06:55:25Z","state":"stopped"}}]`
	got = replayShim(t, stopped, 0).List()
	if len(got) != 1 || got[0].State != "stopped" {
		t.Fatalf("a stopped container = %#v", got)
	}
	if len(got[0].Networks) != 1 || got[0].Networks[0] != "proj-net" {
		t.Errorf("a stopped container still belongs to its network; got %#v", got[0].Networks)
	}
}

// The network listing, and which of them the runtime made for itself.
func TestFidelityNetworksReadsTheRealListing(t *testing.T) {
	const real = `[{"configuration":{"creationDate":"2026-07-22T07:47:15Z","labels":{},"mode":"nat",` +
		`"name":"agent-sandbox-net","options":{},"plugin":"container-network-vmnet"},"id":"agent-sandbox-net",` +
		`"status":{"ipv4Gateway":"192.168.65.1","ipv4Subnet":"192.168.65.0/24"}},` +
		`{"configuration":{"creationDate":"2026-08-21T00:06:11Z","labels":{"com.apple.container.resource.role":"builtin"},` +
		`"mode":"nat","name":"default","options":{},"plugin":"container-network-vmnet"},"id":"default",` +
		`"status":{"ipv4Gateway":"192.168.69.1","ipv4Subnet":"192.168.69.0/24"}}]`
	got := replayShim(t, real, 0).Networks()
	if len(got) != 2 {
		t.Fatalf("two networks in the real listing, got %#v", got)
	}
	if got[0].Name != "agent-sandbox-net" || got[0].Builtin {
		t.Errorf("a network made for a project carries no label: %#v", got[0])
	}
	if got[1].Name != "default" || !got[1].Builtin {
		t.Errorf("`default` is the runtime's own: %#v", got[1])
	}
	// A listing that did not come back is not a machine with no networks, and
	// the caller can only tell them apart if this says nil.
	if n := replayShim(t, "", 1).Networks(); n != nil {
		t.Errorf("a failed listing is nil, got %#v", n)
	}
	if n := replayShim(t, "not json", 0).Networks(); n != nil {
		t.Errorf("a listing that would not parse is nil, got %#v", n)
	}
}

// The interface address comes from the running side.
//
// A container's inspect document has two lists called networks, a few lines
// apart, and the second was added to this parser's struct later. What this
// holds is that the address is taken from the one that has addresses — a parser
// reaching for the other finds a network name where an address should be, and
// the assert below says which it got.
//
// It does not hold anything about the two names differing. Only the address is
// read here, so a document whose two lists agree fails this the same way. Where
// the difference between the lists is made visible is the shims' own tests,
// which look at both.
func TestFidelityInspectReadsTheRunningSideForTheAddress(t *testing.T) {
	const real = `[{"status":{"state":"running","networks":[{"network":"demo-net",` +
		`"ipv4Address":"192.168.64.10/24","ipv6Address":"fdee::10/64","ipv4Gateway":"192.168.64.1"}]},` +
		`"configuration":{"networks":[{"network":"demo-net-configured"}],` +
		`"publishedPorts":[{"containerPort":8080,"hostAddress":"0.0.0.0","hostPort":8080,"proto":"tcp"}]}}]`
	got := replayShim(t, real, 0).Inspect("web")
	if !got.Exists || got.State != "running" {
		t.Fatalf("Inspect = %#v", got)
	}
	if got.IP != "192.168.64.10" {
		t.Errorf("IP = %q, want the address under status.networks", got.IP)
	}
	// The published port's 0.0.0.0 is the other thing in this document that
	// looks like an address and is not the container's.
	if got.IP == "0.0.0.0" {
		t.Error("a published port's host address is not the container's address")
	}
}

// Two errors whose format carries the name of the thing and the CLI's own
// words about it, in that order: `creating network %q: %w\n%s` and
// `starting %q: %w\n%s`. Exchanging the name and the output leaves both
// compiling and both tests above green — TestStartSurfacesError only asked
// whether an error came back at all (`swaps -sweep ./internal/runtime` found
// both). Read the other way round, the first line of the error names the
// CLI's complaint as the thing that failed and puts the name where the
// explanation goes. Both are compared whole — the wording, that is: whether
// the CLI's error stays unwrappable (%w rather than %v) is a different
// property, and nothing here pins it.
func TestTheStartErrorNamesTheContainerBeforeTheCLIsWords(t *testing.T) {
	err := replayShim(t, "Error: container not found: ghost\n", 1).Start("ghost")
	if err == nil {
		t.Fatal("Start should surface an error when the container is missing")
	}
	want := "starting \"ghost\": exit status 1\nError: container not found: ghost"
	if err.Error() != want {
		t.Errorf("Start said:\n%q\nwant:\n%q", err.Error(), want)
	}
}

func TestTheNetworkErrorNamesTheNetworkBeforeTheCLIsWords(t *testing.T) {
	created, err := replayShim(t, "Error: no such subnet available\n", 1).EnsureNetwork("demo-net", false)
	if err == nil || created {
		t.Fatalf("a failed `network create` should come back as an error, got created=%v err=%v", created, err)
	}
	want := "creating network \"demo-net\": exit status 1\nError: no such subnet available"
	if err.Error() != want {
		t.Errorf("EnsureNetwork said:\n%q\nwant:\n%q", err.Error(), want)
	}
}

// `run --name <name>` on container 1.4.1 when the name is taken: one sentence,
// the same for a running and a stopped holder (measured, #912), and the word
// pair `already exists` is shared with the network-name clash. The helper wants
// the whole sentence with this name in it.
func TestFidelityRunRefusedNameTaken(t *testing.T) {
	const real = "Error: container with id web.demo.opossum already exists\n"
	taken := &RunError{Err: errors.New("exit status 1"), Stderr: real}
	if !RunRefusedNameTaken(taken, "web.demo.opossum") {
		t.Error("the real refusal for this name must be recognised")
	}
	if RunRefusedNameTaken(taken, "db.demo.opossum") {
		t.Error("a refusal about another container is not this one's")
	}
	if RunRefusedNameTaken(fmt.Errorf("wrapped: %w", taken), "web.demo.opossum") == false {
		t.Error("the refusal should be found through a wrapping error")
	}
	// The spelling the race itself produces (the holder still being created).
	racing := &RunError{Err: errors.New("exit status 1"), Stderr: "Error: container already exists: web.demo.opossum\n"}
	if !RunRefusedNameTaken(racing, "web.demo.opossum") {
		t.Error("the mid-creation spelling of the same refusal must be recognised")
	}
	if RunRefusedNameTaken(racing, "db.demo.opossum") {
		t.Error("the mid-creation spelling about another container is not this one's")
	}
	for _, other := range []string{
		"Error: network demo-net already exists\n", // the network clash shares the words
		"Error: HTTP request to https://registry-1.docker.io/v2/library/no-such/manifests/latest failed with response: 401 Unauthorized.\n",
		"Error: container ID bad name is not a valid container ID\n",
		"",
	} {
		if RunRefusedNameTaken(&RunError{Err: errors.New("exit status 1"), Stderr: other}, "web.demo.opossum") {
			t.Errorf("must not read %q as the name being taken", other)
		}
	}
	if RunRefusedNameTaken(errors.New("exit status 1"), "web.demo.opossum") {
		t.Error("an error that is not a RunError carries no stderr to read")
	}
}

// A seed's name is one container 1.4.1 creates: at most 63 characters, starting
// with a letter or digit and holding only letters, digits, `_`, `.` and `-`
// (measured). A name that fits is left as it was, so a seed left running by an
// older opossum is still found; a longer one is cut and hashed, the same way
// every time, and two volumes sharing the kept part get two names.
func TestSeedContainerNameIsOneTheRuntimeCreates(t *testing.T) {
	v := func(prefix string, n int) string { return prefix + strings.Repeat("v", n-len(prefix)) }
	valid := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
	for _, tc := range []struct {
		volume string
		kept   bool // the name is seed-<volume>.opossum as before
	}{
		{"demo_data", true},
		{v("a", 50), true}, // seed-<50>.opossum is 63
		{v("a", 51), false},
		{v("a", 52), false},
		{v("a", 255), false},
		{v("Demo.data-x_", 64), false},
	} {
		t.Run(strconv.Itoa(len(tc.volume)), func(t *testing.T) {
			got := SeedContainerName(tc.volume)
			if len(got) > 63 || !valid.MatchString(got) {
				t.Errorf("SeedContainerName(%q) = %q (%d characters), not a container name the runtime creates", tc.volume, got, len(got))
			}
			if want := "seed-" + tc.volume + ".opossum"; (got == want) != tc.kept {
				t.Errorf("SeedContainerName(%q) = %q; want it kept as %q: %v", tc.volume, got, want, tc.kept)
			}
			if !tc.kept && (len(got) != 63 || !strings.HasPrefix(got, "seed-"+tc.volume[:37]+"-") || !strings.HasSuffix(got, ".opossum")) {
				t.Errorf("SeedContainerName(%q) = %q, want seed-<the first 37 characters>-<hash>.opossum, 63 characters", tc.volume, got)
			}
			if again := SeedContainerName(tc.volume); again != got {
				t.Errorf("SeedContainerName is not the same twice: %q, %q", got, again)
			}
		})
	}
	a, b := v("shared", 60)+"a", v("shared", 60)+"b"
	if SeedContainerName(a) == SeedContainerName(b) {
		t.Errorf("two volumes sharing the kept part got one seed name %q", SeedContainerName(a))
	}
	// Differing only in case after the kept part: a volume key may use upper case.
	e, f := v("shared", 60)+"A", v("shared", 60)+"a"
	if SeedContainerName(e) == SeedContainerName(f) {
		t.Errorf("two volumes differing only in case got one seed name %q", SeedContainerName(e))
	}
	// The name itself, written out: a seed left behind by one opossum has to be
	// found by the next, so what the name is made of cannot change quietly
	// (sha256 of the whole volume name, its first 12 hex digits).
	long := "demo_" + strings.Repeat("d", 60)
	if got, want := SeedContainerName(long), "seed-demo_dddddddddddddddddddddddddddddddd-a7ae399d2d2b.opossum"; got != want {
		t.Errorf("SeedContainerName(%q) = %q, want %q", long, got, want)
	}
}

// The seed of a volume with a long name is run and cleared under the shortened
// name, the same one both times.
func TestSeedVolumeArgvWithALongVolumeName(t *testing.T) {
	rt, read := loggingShim(t)
	vol := "demo_" + strings.Repeat("d", 60)
	rt.SeedVolume(vol, "img:1", "/src")
	lines := read()
	name := SeedContainerName(vol)
	if len(name) > 63 {
		t.Fatalf("the seed name %q is %d characters", name, len(name))
	}
	if len(lines) < 2 || !strings.Contains(lines[len(lines)-1], " --name "+name+" ") || lines[len(lines)-2] != "delete --force "+name {
		t.Errorf("want the stale seed cleared and the seed run as %q, got %q", name, lines)
	}
}

// A published range is one entry covering a span, so the ports a container
// holds are not the ports its entries name.
//
// The runtime answers `-p 47010-47012:80-82` with a single entry: hostPort
// 47010, containerPort 80, count 3 (measured on container 1.4.1). A reader that
// took hostPort alone would have 47011 and 47012 as somebody else's — and they
// are the same container's, bound at the same moment.
func TestAPublishedEntryCoversItsWholeSpan(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   PortMapping
		want []PortMapping
	}{
		{
			name: "a range walks both sides together",
			in:   PortMapping{"0.0.0.0", 47010, 80, "tcp", 3},
			want: []PortMapping{
				{"0.0.0.0", 47010, 80, "tcp", 1},
				{"0.0.0.0", 47011, 81, "tcp", 1},
				{"0.0.0.0", 47012, 82, "tcp", 1},
			},
		},
		{
			name: "a single port is itself",
			in:   PortMapping{"127.0.0.1", 47020, 90, "udp", 1},
			want: []PortMapping{{"127.0.0.1", 47020, 90, "udp", 1}},
		},
		{
			// What an answer from before this field existed looks like. Reading
			// it as no ports at all would make every such container look like it
			// holds nothing.
			name: "no count at all is one port",
			in:   PortMapping{"0.0.0.0", 47030, 100, "tcp", 0},
			want: []PortMapping{{"0.0.0.0", 47030, 100, "tcp", 1}},
		},
		{
			// A count that runs off the end stops at the last host port there
			// is. The runtime cannot publish past it, so an answer that says so
			// is already wrong; the ports below it are still this container's.
			name: "a count running off the end stops at the last port",
			in:   PortMapping{"0.0.0.0", 65534, 80, "tcp", 3},
			want: []PortMapping{
				{"0.0.0.0", 65534, 80, "tcp", 1},
				{"0.0.0.0", 65535, 81, "tcp", 1},
			},
		},
		{
			// The last host port, counted as itself: one port, not none. The
			// arithmetic that stops the walk has to leave this one standing.
			name: "the last port with a count of one is itself",
			in:   PortMapping{"0.0.0.0", 65535, 80, "tcp", 1},
			want: []PortMapping{{"0.0.0.0", 65535, 80, "tcp", 1}},
		},
		{
			// A count no run could produce. Walked as written it asks for as
			// many entries as it says, as memory, before anything reads one of
			// them — and the real answers this guards against are far larger
			// than this row needs to be to reach it.
			name: "a count larger than the port space is cut to it",
			in:   PortMapping{"0.0.0.0", 65535, 80, "tcp", 70000},
			want: []PortMapping{{"0.0.0.0", 65535, 80, "tcp", 1}},
		},
		{
			// A host port past the last one there is. Nothing can publish it,
			// so the count is meaningless, but the entry is still an answer
			// about one port — and the arithmetic that cuts the walk short
			// gives a NEGATIVE length here unless it is put back to one.
			name: "a host port past the end is still one port",
			in:   PortMapping{"0.0.0.0", 70000, 80, "tcp", 3},
			want: []PortMapping{{"0.0.0.0", 70000, 80, "tcp", 1}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in.Span()
			if len(got) != len(tc.want) {
				t.Fatalf("Span() gave %d ports, want %d: %v", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("port %d of the span is %v, want %v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

// A network label with no value is given as the key alone: `network create` reads `--label=k=` as the key `k=` and refuses it
// (`invalid_label_key_content`, container 1.5.0), where `--label=k` is `k` with an empty value, which docker compose makes (#1816). A
// value that is something, one that is only `=`, and a key that is nothing are given as they are.
func TestANetworkLabelWithNoValueIsGivenAsTheKeyAlone(t *testing.T) {
	for _, tc := range []struct{ name, label, want string }{
		{"no value", "k=", "--label=k"},
		{"a value", "k=v", "--label=k=v"},
		{"a value that is an equals sign", "k==", "--label=k=="},
		{"a value with an equals sign in it", "k=a=", "--label=k=a="},
		{"the key alone", "k", "--label=k"},
		{"a key that starts with a dash and no value", "-x=", "--label=-x"},
		{"no key", "=", "--label=="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt, read := loggingShim(t)
			if _, err := rt.EnsureNetworkLabeled("demo-net", false, []string{tc.label}, NetworkSubnets{}); err != nil {
				t.Fatalf("EnsureNetworkLabeled: %v", err)
			}
			var create string
			for _, l := range read() {
				if strings.HasPrefix(l, "network create ") {
					create = l
				}
			}
			if want := "network create " + tc.want + " demo-net"; create != want {
				t.Errorf("network create argv = %q, want %q", create, want)
			}
		})
	}
}
