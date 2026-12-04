//go:build !windows

package rag

import (
	"context"
	"errors"
	"testing"
)

func TestNonWindowsOCRIsUnavailable(t *testing.T) {
	worker := newOCR()
	ctx := context.Background()
	if _, err := worker.Probe(ctx, "auto"); !errors.Is(err, ErrLocalOCRUnavailable) {
		t.Fatalf("probe: %v", err)
	}
	if _, err := worker.Image(ctx, "image", "auto", false); !errors.Is(err, ErrLocalOCRUnavailable) {
		t.Fatalf("image: %v", err)
	}
	if _, err := worker.PDF(ctx, []byte("%PDF-1.4"), "auto", 1); !errors.Is(err, ErrLocalOCRUnavailable) {
		t.Fatalf("PDF: %v", err)
	}
	if worker.Warm() {
		t.Fatal("unavailable OCR is warm")
	}
	if err := worker.Close(); err != nil {
		t.Fatal(err)
	}
}
