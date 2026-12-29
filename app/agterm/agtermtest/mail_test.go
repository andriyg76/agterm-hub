package agtermtest

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMail_BoxOfAPane(t *testing.T) {
	app := Start(t)
	id := app.AddSession(Session{Left: Pane{ID: "P1"}})
	to := id + ":P1"
	res := done(t, app, "msg.send", "", `{"recipients":["`+to+`","`+id+`:P2"],"body":"hello","identity":"`+to+`"}`)
	assert.Equal(t, []any{to}, res["delivered"])
	assert.Equal(t, []any{map[string]any{"address": id + ":P2", "reason": "unknown pane"}}, res["rejected"])
	read := done(t, app, "msg.read", "", `{"identity":"`+to+`","ack":true}`)
	assert.Equal(t, []any{res["messageID"]}, read["acked"])
	assert.Equal(t, to, read["messages"].([]any)[0].(map[string]any)["from"])
	assert.Empty(t, done(t, app, "msg.read", "", `{"identity":"`+to+`"}`)["messages"])

	app.ChangeSession(id, func(s *Session) { s.Left.Mail = make([]Mail, mailBox) })
	res = done(t, app, "msg.send", "", `{"recipients":["`+to+`"],"body":"hello"}`)
	assert.Equal(t, "mailbox full", res["rejected"].([]any)[0].(map[string]any)["reason"])

	_, refused := send(t, app, "msg.send", "", `{"recipients":["`+id+`:left"],"body":"hello"}`)
	assert.Contains(t, refused, "expected SESSION:PANE")
	_, refused = send(t, app, "msg.send", "", `{"recipients":["`+to+`"],"body":"`+strings.Repeat("a", maxMail+1)+`"}`)
	assert.Contains(t, refused, "message body too large")
	_, refused = send(t, app, "msg.ack", "", `{"identity":"`+id+`:P2","ids":["M1"]}`)
	assert.Contains(t, refused, "unknown pane")
}
