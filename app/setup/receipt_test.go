package setup

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReceipt_NotesWhatWasNotThere(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a", "b", "f")
	var r receipt
	r.config("")
	r.config("")
	r.file(path)
	r.file(path)
	assert.Equal(t, receipt{Configs: []string{""}, Files: []string{path},
		Made: []string{filepath.Join(root, "a"), filepath.Join(root, "a", "b"), path}}, r)
	assert.True(t, r.made(path))
	assert.False(t, r.made(root))
}

func TestSetup_ReceiptThatIsBrokenIsEmpty(t *testing.T) {
	d := newDesk(t)
	assert.Equal(t, receipt{}, d.receipt())
	d.put(d.receiptPath(), "{broken")
	assert.Equal(t, receipt{}, d.receipt())
	r := receipt{Configs: []string{"/a"}, Files: []string{"/b"}, Made: []string{"/c"}}
	d.put(d.receiptPath(), r.text())
	assert.Equal(t, r, d.receipt())
}
