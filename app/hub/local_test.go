package hub

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReported_ATextToAnotherSessionIsNoReport(t *testing.T) {
	// a session that answered a note counted as one that stopped without a word
	pattern := reported("/bin/agterm-hub")
	for line, want := range map[string]bool{"/bin/agterm-hub stage planning x": true, "'/bin/agterm-hub' finish x": true,
		"/bin/agterm-hub tell 5 x": false, "/bin/agterm-hub new app x y": false, "/bin/agterm-hub history": false} {
		assert.Equal(t, want, pattern.MatchString(line), line)
	}
}

func TestNow_IsInTheZoneOfThisMac(t *testing.T) {
	at := now()
	assert.Equal(t, at.Local().Format("15:04 -0700"), at.Format("15:04 -0700"))
	t.Setenv("TZ", "UTC")
	assert.NotNil(t, now().Location())
}
