package audit

import (
	"strings"
	"time"
)

type Actor struct {
	Type string
	ID   string
	Org  string
}

func (a Actor) Normalize() Actor {
	a.Type = strings.ToUpper(strings.TrimSpace(a.Type))
	a.ID = strings.TrimSpace(a.ID)
	a.Org = strings.TrimSpace(a.Org)
	return a
}

type Target struct {
	Type string
	ID   string
}

func (t Target) Normalize() Target {
	t.Type = strings.ToUpper(strings.TrimSpace(t.Type))
	t.ID = strings.TrimSpace(t.ID)
	return t
}

type Event struct {
	EventID       string
	Org           string
	Actor         Actor
	Action        Action
	Target        Target
	CorrelationID string
	TraceID       string
	SpanID        string
	RequestID     string
	At            time.Time
	Meta          map[string]string
}

func (e Event) Normalize() Event {
	e.Org = strings.TrimSpace(e.Org)
	e.EventID = strings.TrimSpace(e.EventID)
	e.Actor = e.Actor.Normalize()
	e.Target = e.Target.Normalize()
	e.Action = e.Action.Normalize()
	e.CorrelationID = strings.TrimSpace(e.CorrelationID)
	e.TraceID = strings.TrimSpace(e.TraceID)
	e.SpanID = strings.TrimSpace(e.SpanID)
	e.RequestID = strings.TrimSpace(e.RequestID)
	e.At = e.At.UTC()
	return e
}
