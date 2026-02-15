package audit

import "strings"

type Action string

func (a Action) String() string { return string(a) }

func (a Action) Normalize() Action {
	return Action(strings.ToUpper(strings.TrimSpace(string(a))))
}

func (a Action) Valid() bool {
	v := strings.TrimSpace(string(a))
	return v != "" && len(v) <= 64
}
