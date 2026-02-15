package audit

import "context"

type Writer interface {
	Write(ctx context.Context, e Event) error
}

type SafeWriter struct {
	Inner    Writer
	Redactor Redactor
	Validate ValidateOptions
}

func NewSafeWriter(inner Writer, redactor Redactor, vopts ValidateOptions) *SafeWriter {
	if redactor.Blocklist == nil && len(redactor.Rules) == 0 && redactor.MaskWith == "" {
		redactor = DefaultRedactor()
	}

	if vopts == (ValidateOptions{}) {
		vopts = DefaultValidateOptions()
	}
	return &SafeWriter{
		Inner:    inner,
		Redactor: redactor,
		Validate: vopts,
	}
}

func (w *SafeWriter) Write(ctx context.Context, e Event) error {
	if w.Inner == nil {
		return ErrWriterFailed
	}
	e = e.Normalize()

	e.Meta = w.Redactor.Redact(e.Meta)

	if err := Validate(e, w.Validate); err != nil {
		return err
	}

	if err := w.Inner.Write(ctx, e); err != nil {
		return err
	}
	return nil
}
