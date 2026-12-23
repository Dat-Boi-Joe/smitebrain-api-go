package smitebrain_test

import (
	"os"
	"regexp"
	"testing"

	smitebrain "github.com/Dat-Boi-Joe/smitebrain-api-go"
)

// The User-Agent reports Version, and a released tag cannot be corrected, so
// the constant must not be left behind when the changelog moves on.
func TestVersionIsTheNewestInTheChangelog(t *testing.T) {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	newest := regexp.MustCompile(`(?m)^## \[(\d[^\]]*)\]`).FindSubmatch(changelog)
	if newest == nil {
		t.Fatal("the changelog names no version")
	}
	equal(t, "version", smitebrain.Version, string(newest[1]))
}
