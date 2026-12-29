package review

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/store"
)

func TestApproved_OnlyASubmitThatArrivedCounts(t *testing.T) {
	tests := []struct {
		name    string
		found   *store.Approval
		pending bool
		err     string
	}{
		{"approved", &store.Approval{Review: "R1", State: "approved", Revision: 7, By: store.AuthorUser}, false, ""},
		{"on its way", &store.Approval{Review: "R1", State: "asked", At: 90}, true, ""},
		{"asked long ago", &store.Approval{Review: "R1", State: "asked", At: 80}, false, "Nobody can tell whether the approval of this review arrived, so it counts as none"},
		{"unknown", &store.Approval{Review: "R1", State: "unknown", At: 99}, false, "Nobody can tell whether the approval of this review arrived, so it counts as none"},
		{"no record", nil, false, "This review was not approved in the hub"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, pending, err := Approved(tt.found, 100)
			assert.Equal(t, tt.pending, pending)
			if tt.err != "" {
				require.EqualError(t, err, tt.err)
				assert.Zero(t, got)
				return
			}
			require.NoError(t, err)
			if !pending {
				assert.JSONEq(t, `{"review":"R1","revision":7,"by":"user"}`, asJSON(t, got))
			}
		})
	}
}
