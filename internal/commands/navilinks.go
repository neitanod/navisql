package commands

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/neitanod/navisql/internal/output"
)

// naviTagPattern is the only output of `navi --add` that counts as a tag.
var naviTagPattern = regexp.MustCompile(`^\[navi ([A-Za-z0-9]+)\]$`)

// linkGenerator registers shortcuts through the navi command. navi owns
// ~/.navi/links: it picks the key, keeps the shortcuts of earlier commands and
// quotes every argument. Without navi in PATH no shortcut is registered and
// the output carries no tag.
type linkGenerator struct {
	naviPath string
}

func newLinkGenerator() *linkGenerator {
	path, err := exec.LookPath("navi")
	if err != nil {
		return &linkGenerator{}
	}
	return &linkGenerator{naviPath: path}
}

// AddCommand registers a command given as separate arguments and returns its
// key, or "" when it could not be registered. navi quotes each argument, so a
// value read from the database cannot add a second command.
func (lg *linkGenerator) AddCommand(args ...string) string {
	return lg.register(append([]string{"--add", "--"}, args...)...)
}

// AddURL registers a URL and returns its key, or "" when it could not be
// registered.
func (lg *linkGenerator) AddURL(url string) string {
	return lg.register("--add", url)
}

func (lg *linkGenerator) register(naviArgs ...string) string {
	if lg.naviPath == "" {
		return ""
	}
	cmd := exec.Command(lg.naviPath, naviArgs...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	match := naviTagPattern.FindStringSubmatch(strings.TrimSuffix(string(out), "\n"))
	if match == nil {
		return ""
	}
	return match[1]
}

// naviTag formats the clickable tag of a key, or "" for an empty key.
func naviTag(key string) string {
	if key == "" {
		return ""
	}
	return fmt.Sprintf("%s[navi %s]%s", output.Yellow, key, output.Normal)
}
