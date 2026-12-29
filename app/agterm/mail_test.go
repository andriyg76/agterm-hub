package agterm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/agterm-hub/app/agterm/agtermtest"
)

func TestClient_MailOfAPane(t *testing.T) {
	app := agtermtest.Start(t)
	id := app.AddSession(agtermtest.Session{Left: agtermtest.Pane{ID: paneID}})
	c, ctx, to := New(app.Socket()), t.Context(), Address(id, paneID)
	ids := make([]string, 0, MailBatch+1)
	for range MailBatch + 1 {
		mail, err := c.SendMail(ctx, to, "[cc 41]")
		require.NoError(t, err)
		ids = append(ids, mail)
	}
	mail, err := c.ReadMail(ctx, to)
	require.NoError(t, err)
	require.Len(t, mail, MailBatch)
	assert.Equal(t, ids[0], mail[0].ID)
	assert.Equal(t, "[cc 41]", mail[0].Body)
	assert.Empty(t, mail[0].From)
	assert.Positive(t, mail[0].Sent)

	require.NoError(t, c.AckMail(ctx, to, append(ids[:MailBatch:MailBatch], "gone")...))
	mail, err = c.ReadMail(ctx, to)
	require.NoError(t, err)
	require.Len(t, mail, 1)
	assert.Equal(t, ids[MailBatch], mail[0].ID)
}

func TestClient_MailThatNobodyGets(t *testing.T) {
	app := agtermtest.Start(t)
	id := app.AddSession(agtermtest.Session{})
	c := New(app.Socket())
	_, err := c.SendMail(t.Context(), Address(id, paneID), "[cc 41]")
	var refusal *RefusedError
	require.ErrorAs(t, err, &refusal)
	assert.Equal(t, "unknown pane", refusal.Text)
	_, err = c.ReadMail(t.Context(), Address(id, paneID))
	require.ErrorAs(t, err, &refusal)

	c, _ = replying(t, `{"ok":true,"result":{"messageID":"M1","rejected":[{"address":"X","reason":"unreachable","detail":"no route"}]}}`)
	_, err = c.SendMail(t.Context(), Address(id, paneID), "[cc 41]")
	require.EqualError(t, err, "unreachable: no route")
}
