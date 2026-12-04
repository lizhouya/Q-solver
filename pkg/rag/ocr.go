package rag

import (
	"context"
	"errors"
)

var ErrLocalOCRUnavailable = errors.New("local OCR is unavailable")

type ocrCapabilities struct {
	MaxImageDimension int  `json:"maxImageDimension"`
	PDF               bool `json:"pdf"`
}
type localOCR interface {
	Probe(context.Context, string) (ocrCapabilities, error)
	Image(context.Context, string, string, bool) (string, error)
	PDF(context.Context, []byte, string, int) (string, error)
	Warm() bool
	Close() error
}
