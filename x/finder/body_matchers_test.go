package finder_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/goutil/x/finder"
)

func TestBodyMatchers_eachGetsWholeBody(t *testing.T) {
	const want = "first line\nsecond line\n"
	fp := filepath.Join(t.TempDir(), "body.txt")
	assert.NoErr(t, os.WriteFile(fp, []byte(want), 0o644))

	var seen []string
	readAll := finder.BodyMatcherFunc(func(_ string, body *bytes.Buffer) bool {
		seen = append(seen, body.String())
		// reads the buffer, and writes to it
		line, err := body.ReadString('\n')
		body.Reset()
		body.WriteString("CHANGED")
		return err == nil && strings.HasPrefix(line, "first")
	})

	mf := finder.NewBodyMatchers(readAll, readAll)
	mf.AddMatcher(readAll)

	assert.True(t, mf.Apply(newMockElem(fp)))
	assert.Eq(t, []string{want, want, want}, seen)
}
