package hooks

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvent_TheWireKeepsItsNames(t *testing.T) {
	// waiters of an older program are at the other end for days
	data, err := json.Marshal(Event{Hook: Wait, Window: "W1", Session: "S1", PaneID: "P1", Slot: "left", At: 1.5, Payload: json.RawMessage(`{"a":1}`)})
	require.NoError(t, err)
	assert.JSONEq(t, `{"hook":"wait","window":"W1","session":"S1","pane":"P1","slot":"left","at":1.5,"payload":{"a":1}}`, string(data))
	data, err = json.Marshal(Reply{Stdout: "o", Stderr: "e", Code: 2})
	require.NoError(t, err)
	assert.JSONEq(t, `{"stdout":"o","stderr":"e","code":2}`, string(data))
	data, err = json.Marshal(ack{Got: true})
	require.NoError(t, err)
	assert.JSONEq(t, `{"got":true}`, string(data))
}
