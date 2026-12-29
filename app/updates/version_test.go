package updates

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewer_ComparesOnlyReleases(t *testing.T) {
	const build = "-abc1234-20260102T150405"
	tests := []struct {
		name, revision, than string
		want                 bool
	}{
		{"next patch", "v1.2.1" + build, "v1.2.0" + build, true},
		{"by number and not by letter", "v1.10.0" + build, "v1.9.9" + build, true},
		{"the same", "v1.2.0" + build, "v1.2.0" + build, false},
		{"an older one", "v1.1.9" + build, "v1.2.0" + build, false},
		{"over a build of a branch", "v1.2.0" + build, "master" + build, false},
		{"a build of a branch", "master" + build, "v1.2.0" + build, false},
		{"a tag that is no release", "v1.3.0-rc1" + build, "v1.2.0" + build, false},
		{"no version", "unknown", "v1.2.0" + build, false},
		{"over no version", "v1.2.0" + build, "unknown", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, Newer(tt.revision, tt.than)) })
	}
}
