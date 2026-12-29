package agterm

import (
	"context"
	"unicode/utf8"
)

// MailBatch is the most messages one read of a mailbox gives.
const MailBatch = 32

// Mail is a message in the mailbox of a pane.
type Mail struct {
	ID   string  `json:"id"`
	From string  `json:"from"` // address of the sender, "" for an anonymous one
	Sent float64 `json:"ts"`
	Body string  `json:"body"`
}

// Address is where the mail of a pane goes.
func Address(session, paneID string) string { return session + ":" + paneID }

// SendMail puts a message into the mailbox of a pane, without a sender, and gives its id. A mailbox that did not take
// it is a refusal.
func (c *Client) SendMail(ctx context.Context, address, body string) (string, error) {
	const cmd = "msg.send"
	if !utf8.ValidString(body) {
		return "", &RefusedError{Cmd: cmd, Text: "the message is not valid UTF-8"}
	}
	res, err := ask[struct {
		MessageID string `json:"messageID"`
		Rejected  []struct {
			Reason string `json:"reason"`
			Detail string `json:"detail"`
		} `json:"rejected"`
	}](ctx, c, request{Cmd: cmd, Args: args{Recipients: []string{address}, Body: body}})
	if err != nil {
		return "", err
	}
	if len(res.Rejected) > 0 {
		text := res.Rejected[0].Reason
		if res.Rejected[0].Detail != "" {
			text += ": " + res.Rejected[0].Detail
		}
		return "", &RefusedError{Cmd: cmd, Text: text}
	}
	return res.MessageID, nil
}

// ReadMail gives the oldest messages of a mailbox, at most MailBatch, and leaves them there.
func (c *Client) ReadMail(ctx context.Context, address string) ([]Mail, error) {
	res, err := ask[struct {
		Messages []Mail `json:"messages"`
	}](ctx, c, request{Cmd: "msg.read", Args: args{Identity: address}})
	return res.Messages, err
}

// AckMail takes messages out of a mailbox. Those that are not there any more are no error.
func (c *Client) AckMail(ctx context.Context, address string, ids ...string) error {
	_, err := c.call(ctx, request{Cmd: "msg.ack", Args: args{Identity: address, IDs: ids}})
	return err
}
