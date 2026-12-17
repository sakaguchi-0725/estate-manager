package mock

import (
	"context"
	"errors"
	"slices"
	"sync"
)

type Mail struct {
	To      string
	Subject string
	Body    string
}

type SES struct {
	mu    sync.Mutex
	sent  []Mail
	fails bool
}

func NewSES() *SES {
	return &SES{}
}

func (m *SES) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = nil
	m.fails = false
}

func (m *SES) FailSend() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fails = true
}

func (m *SES) Sent(to string) []Mail {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(m.sent), func(ml Mail) bool { return ml.To != to })
}

func (m *SES) SendMail(_ context.Context, to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fails {
		return errors.New("mock: send mail failed")
	}
	m.sent = append(m.sent, Mail{To: to, Subject: subject, Body: body})
	return nil
}
