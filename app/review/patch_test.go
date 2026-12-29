package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const patch = "diff --git a/src/a.py b/src/a.py\nindex 1..2 100644\n--- a/src/a.py\n+++ b/src/a.py\n@@ -1,3 +1,3 @@ def f\n one\n--- two\n+++ three\n@@ -9 +9,2 @@\n+four\n" +
	"diff --git a/b.py b/b.py\nnew file mode 100644\n--- /dev/null\n+++ b/b.py\n@@ -0,0 +1 @@\n+diff --git a/c b/c\n" +
	"diff --git a/old b/new\nsimilarity index 100%\nrename from old\nrename to new\n"

func TestFilesIn_ChangedLinesThatLookLikeHeaders(t *testing.T) {
	assert.Equal(t, []file{
		{path: "src/a.py", status: "M", lines: []string{"--- two", "+++ three", "+four"}},
		{path: "b.py", status: "A", lines: []string{"+diff --git a/c b/c"}},
		{path: "new", status: "R"},
	}, filesIn(patch))
}

func TestFilesIn_ConflictsAndOddNames(t *testing.T) {
	got := filesIn("a line before the first file\n" +
		"diff --git a/x b/y.py b/x b/y.py\n--- a/x b/y.py\n+++ b/x b/y.py\n@@ -1 +1 @@\n-a\n+b\n" +
		"diff --cc both.py\nindex 1,2..0\n--- a/both.py\n+++ b/both.py\n@@@ -1,1 -1,1 +1,5 @@@\n++<<<<<<< ours\n +one\n" +
		"* Unmerged path gone.py\n" +
		"diff --git \"a/\\303\\244\" \"b/\\303\\244\"\nold mode 100644\nnew mode 100755\n" +
		"diff --git a/one b/two\nsimilarity index 100%\ncopy from one\ncopy to two\n" +
		"diff --git a/left b/left\ndeleted file mode 100644\n" +
		"diff --git \n")
	assert.Equal(t, []file{
		{path: "x b/y.py", status: "M", lines: []string{"-a", "+b"}},
		{path: "both.py", status: "M"},
		{path: "gone.py", status: "M"},
		{path: "\\303\\244", status: "M"},
		{path: "two", status: "A"},
		{path: "left", status: "D"},
		{path: "", status: "M"},
	}, got)
	assert.Empty(t, filesIn(""))
}
