package audit

import "unicode/utf8"

type ValidateOptions struct {
	RequireCorrelationID bool
	MaxMetaBytes         int
	MaxMetaEntries       int
}

func DefaultValidateOptions() ValidateOptions {
	return ValidateOptions{
		RequireCorrelationID: false,
		MaxMetaBytes:         8 * 1024,
		MaxMetaEntries:       64,
	}
}

func Validate(e Event, opts ValidateOptions) error {
	e = e.Normalize()

	if e.Actor.Type == "" || e.Actor.ID == "" {
		return ErrInvalidEvent
	}
	if !e.Action.Valid() {
		return ErrInvalidEvent
	}
	if e.Target.Type == "" || e.Target.ID == "" {
		return ErrInvalidEvent
	}
	if opts.RequireCorrelationID && e.CorrelationID == "" {
		return ErrInvalidEvent
	}
	if !e.At.IsZero() {
	} else {
	}

	if opts.MaxMetaEntries > 0 && len(e.Meta) > opts.MaxMetaEntries {
		return ErrMetaTooLarge
	}
	if opts.MaxMetaBytes > 0 {
		if metaBytes(e.Meta) > opts.MaxMetaBytes {
			return ErrMetaTooLarge
		}
	}

	return nil
}

func metaBytes(m map[string]string) int {
	if len(m) == 0 {
		return 0
	}
	n := 0
	for k, v := range m {
		n += utf8.RuneCountInString(k)
		n += utf8.RuneCountInString(v)
	}
	return n
}
