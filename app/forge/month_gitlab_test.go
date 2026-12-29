package forge

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLabMonth_CountsWhatEndedInIt(t *testing.T) {
	f := newFakeLab(t)
	stamps := []string{at(12, 27, 1), at(12, 26, 23), at(11, 1, 0), "2025-12-01T00:00:00Z"}
	merged, closed := make([]object, 0, len(stamps)), make([]object, 0, len(stamps))
	for _, when := range stamps {
		merged, closed = append(merged, object{"merged_at": when}), append(closed, object{"closed_at": when})
	}
	f.rows = map[string][]object{"state=merged": merged, "state=closed": closed, "created_after": {{}, {}, {}, {}}, "created_by_me&state=opened": {{}, {}, {}}}
	got, err := labMonth{labs: []*lab{f.lab()}}.read(t.Context(), monthNow, nil)
	require.NoError(t, err)
	assert.Equal(t, [][]int{{1}, {1}}, got.Merged[monthDays-2:])
	assert.Equal(t, []int{2, 4, 3}, []int{got.Closed, got.Opened, got.Open})
	assert.Equal(t, 1, got.Year.Done[len(got.Year.Done)-monthDays-27])
	assert.Equal(t, []string{labHost}, got.Year.Repos)

	f.asked = nil
	again, err := labMonth{labs: []*lab{f.lab()}}.read(t.Context(), monthNow, got.Year)
	require.NoError(t, err)
	assert.Equal(t, got, again)
	assert.True(t, slices.ContainsFunc(f.asked, func(path string) bool {
		return strings.Contains(path, "state=merged&updated_after="+utc(lastDays(monthNow)[0]))
	}))
	_, err = labMonth{}.read(t.Context(), monthNow, got.Year)
	require.Error(t, err)
	f.broken = []string{"state=opened"}
	_, err = labMonth{labs: []*lab{f.lab()}}.read(t.Context(), monthNow, nil)
	require.ErrorIs(t, err, errGitLab)
}
