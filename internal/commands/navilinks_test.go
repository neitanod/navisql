package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeNavi installs a `navi` script in a temporary directory, puts that
// directory alone in PATH, and returns the file where the script records the
// arguments of every call, one argument per line.
func fakeNavi(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> \"" + log + "\"; done\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "navi"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return log
}

func readCalls(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func TestAddCommandRegistersThroughNaviWithSeparateArguments(t *testing.T) {
	log := fakeNavi(t, "echo '[navi j]'")

	key := newLinkGenerator().AddCommand("navisql", "show", "local", "shop", "users", "it's; echo x", "id")

	if key != "j" {
		t.Fatalf("key = %q, want %q", key, "j")
	}
	want := []string{"--add", "--", "navisql", "show", "local", "shop", "users", "it's; echo x", "id"}
	got := readCalls(t, log)
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("navi was called with %q, want %q", got, want)
	}
}

func TestAddURLRegistersTheURLAsOneArgument(t *testing.T) {
	log := fakeNavi(t, "echo '[navi 3]'")

	key := newLinkGenerator().AddURL("https://example.com/?db=shop&id=1")

	if key != "3" {
		t.Fatalf("key = %q, want %q", key, "3")
	}
	want := []string{"--add", "https://example.com/?db=shop&id=1"}
	got := readCalls(t, log)
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("navi was called with %q, want %q", got, want)
	}
}

func TestNoKeyWhenNaviIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if key := newLinkGenerator().AddCommand("navisql", "show"); key != "" {
		t.Fatalf("key = %q, want empty", key)
	}
}

func TestNoKeyWhenNaviFails(t *testing.T) {
	fakeNavi(t, "echo '[navi j]'; exit 1")

	if key := newLinkGenerator().AddCommand("navisql", "show"); key != "" {
		t.Fatalf("key = %q, want empty", key)
	}
}

func TestNoKeyWhenNaviPrintsSomethingElse(t *testing.T) {
	for _, out := range []string{"", "hello", "[navi j] extra", "[navi j]\n[navi k]", "[navi a;b]"} {
		fakeNavi(t, "printf '%s\\n' '"+out+"'")

		if key := newLinkGenerator().AddCommand("navisql", "show"); key != "" {
			t.Fatalf("output %q gave key %q, want empty", out, key)
		}
	}
}

func TestTagIsEmptyWithoutAKey(t *testing.T) {
	if got := naviTag(""); got != "" {
		t.Fatalf("naviTag(\"\") = %q, want empty", got)
	}
	if got := naviTag("j"); !strings.Contains(got, "[navi j]") {
		t.Fatalf("naviTag(\"j\") = %q, want it to contain [navi j]", got)
	}
}
