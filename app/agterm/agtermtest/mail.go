package agtermtest

import (
	"slices"
	"strings"
)

const (
	maxMail   = 64 << 10
	mailBatch = 32
	mailBox   = 256
)

type mailArgs struct {
	Identity string   `json:"identity"`
	Ack      bool     `json:"ack"`
	IDs      []string `json:"ids"`
}

// mailbox is the pane at an address, nil when there is none.
func (a *App) mailbox(c *call, address string) (*Pane, error) {
	sid, pane, ok := strings.Cut(address, ":")
	if !ok || sid == "" || pane == "" || slices.Contains([]string{left, right, scratch}, pane) {
		return nil, refuse("invalid address %q: expected SESSION:PANE", address)
	}
	s := a.session(sid)
	if s == nil || s.byID(pane) == "" {
		return nil, nil //nolint:nilnil // an address that nobody has is no error for a sender
	}
	p := s.at(s.byID(pane))
	c.about.Window, c.about.Session, c.about.Pane = s.Window, s.ID, p.ID
	return p, nil
}

func (a *App) msgSend(c *call, in struct {
	Recipients []string `json:"recipients"`
	Body       string   `json:"body"`
	Identity   string   `json:"identity"`
}) (out, error) {
	if len(in.Body) > maxMail {
		return nil, refuse("message body too large (%d bytes, max %d)", len(in.Body), maxMail)
	}
	id, delivered, rejected := newID(), []string{}, []out{}
	for _, address := range in.Recipients {
		p, err := a.mailbox(c, address)
		if err != nil {
			return nil, err
		}
		switch {
		case p == nil:
			rejected = append(rejected, out{"address": address, "reason": "unknown pane"})
		case len(p.Mail) >= mailBox:
			rejected = append(rejected, out{"address": address, "reason": "mailbox full"})
		default:
			p.Mail = append(p.Mail, Mail{ID: id, From: in.Identity, Sent: now(), Body: in.Body})
			delivered = append(delivered, address)
			a.emit("message", a.session(c.about.Session), out{"paneID": p.ID, "from": in.Identity, "messageID": id})
		}
	}
	return out{"messageID": id, "delivered": delivered, "rejected": rejected}, nil
}

func (a *App) msgRead(c *call, in mailArgs) (out, error) {
	p, err := a.owner(c, in.Identity)
	if err != nil {
		return nil, err
	}
	batch := p.Mail[:min(mailBatch, len(p.Mail))]
	messages, ids := []out{}, []string{}
	for _, m := range batch {
		one := out{"id": m.ID, "to": in.Identity, "ts": m.Sent, "body": m.Body}
		one.put("from", m.From)
		messages, ids = append(messages, one), append(ids, m.ID)
	}
	res := out{"messages": messages, "remaining": len(p.Mail) - len(batch)}
	if in.Ack {
		res["acked"] = p.take(ids)
	}
	return res, nil
}

func (a *App) msgAck(c *call, in mailArgs) (out, error) {
	p, err := a.owner(c, in.Identity)
	if err != nil {
		return nil, err
	}
	return out{"acked": p.take(in.IDs)}, nil
}

func (a *App) owner(c *call, address string) (*Pane, error) {
	p, err := a.mailbox(c, address)
	if err == nil && p == nil {
		return nil, refuse("unknown pane: %s", address)
	}
	return p, err
}

// take takes messages out of the mailbox and gives the ids that were there.
func (p *Pane) take(ids []string) []string {
	acked := []string{}
	p.Mail = slices.DeleteFunc(p.Mail, func(m Mail) bool {
		if !slices.Contains(ids, m.ID) {
			return false
		}
		acked = append(acked, m.ID)
		return true
	})
	return acked
}
