package audit

import "time"

func NewEvent(actor Actor, action Action, target Target, at time.Time) Event {
	return Event{
		Actor:  actor,
		Action: action,
		Target: target,
		At:     at.UTC(),
		Meta:   map[string]string{},
	}.Normalize()
}

func (e Event) WithCorrelationID(id string) Event {
	e.CorrelationID = id
	return e.Normalize()
}

func (e Event) WithMeta(meta map[string]string) Event {
	e.Meta = cloneMeta(meta)
	return e.Normalize()
}

func (e Event) AddMeta(k, v string) Event {
	if e.Meta == nil {
		e.Meta = map[string]string{}
	}
	e.Meta[k] = v
	return e.Normalize()
}

func cloneMeta(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
