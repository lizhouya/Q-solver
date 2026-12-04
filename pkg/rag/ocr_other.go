//go:build !windows

package rag

import (
	"context"
	"os"
)

type unavailableOCR struct{}

func newOCR() localOCR { return unavailableOCR{} }
func (unavailableOCR) Probe(context.Context, string) (ocrCapabilities, error) {
	return ocrCapabilities{}, ErrLocalOCRUnavailable
}
func (unavailableOCR) Image(context.Context, string, string, bool) (string, error) {
	return "", ErrLocalOCRUnavailable
}
func (unavailableOCR) PDF(context.Context, []byte, string, int) (string, error) {
	return "", ErrLocalOCRUnavailable
}
func (unavailableOCR) Warm() bool        { return false }
func (unavailableOCR) Close() error      { return nil }
func isReparsePoint(os.FileInfo) bool    { return false }
func isHiddenDirectory(os.FileInfo) bool { return false }
