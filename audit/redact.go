package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

type RedactMode uint8

const (
	RedactRemove RedactMode = iota + 1
	RedactMask
	RedactHash
)

type RedactRule struct {
	KeyPattern *regexp.Regexp
	Mode       RedactMode
}

type Redactor struct {
	Blocklist map[string]RedactMode
	Rules     []RedactRule
	MaskWith  string
}

func DefaultRedactor() Redactor {
	return Redactor{
		Blocklist: map[string]RedactMode{
			"password":      RedactRemove,
			"pin":           RedactRemove,
			"token":         RedactHash,
			"secret":        RedactRemove,
			"private_key":   RedactRemove,
			"mnemonic":      RedactRemove,
			"api_key":       RedactHash,
			"authorization": RedactHash,
		},
		MaskWith: "***",
	}
}

func (r Redactor) Redact(meta map[string]string) map[string]string {
	if meta == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(meta))

	for k, v := range meta {
		nk := strings.TrimSpace(k)
		if nk == "" {
			continue
		}
		lk := strings.ToLower(nk)

		mode, ok := r.Blocklist[lk]
		if !ok {
			for _, rule := range r.Rules {
				if rule.KeyPattern != nil && rule.KeyPattern.MatchString(lk) {
					mode = rule.Mode
					ok = true
					break
				}
			}
		}

		if !ok {
			out[nk] = v
			continue
		}

		switch mode {
		case RedactRemove:
		case RedactMask:
			out[nk] = r.maskValue(v)
		case RedactHash:
			out[nk] = hashValue(v)
		default:
		}
	}

	return out
}

func (r Redactor) maskValue(_ string) string {
	if r.MaskWith != "" {
		return r.MaskWith
	}
	return "***"
}

func hashValue(v string) string {
	sum := sha256.Sum256([]byte(v))
	return "sha256:" + hex.EncodeToString(sum[:])
}
