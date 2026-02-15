package audit

import "errors"

var (
	ErrInvalidEvent = errors.New("invalid audit event")
	ErrMetaTooLarge = errors.New("meta too large")
	ErrWriterFailed = errors.New("writer failed")
)
