//go:build windows

package rag

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func testOCRImage(t *testing.T) string {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 128, 64))
	for i := range img.Pix {
		img.Pix[i] = color.GrayModel.Convert(color.White).(color.Gray).Y
	}
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(body.Bytes())
}
func TestWindowsOCRImageResize(t *testing.T) {
	result, err := fitOCRImage(context.Background(), testOCRImage(t), 32)
	if err != nil {
		t.Fatal(err)
	}
	_, payload, _ := strings.Cut(result, ",")
	body, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(body))
	if err != nil || cfg.Width != 32 || cfg.Height != 16 {
		t.Fatalf("resize: %+v %v", cfg, err)
	}
}
func TestWindowsOCRWinRTWorker(t *testing.T) {
	if os.Getenv("QSOLVER_TEST_WINRT_OCR") != "1" {
		t.Skip("WinRT integration test requires an installed Windows OCR language")
	}
	worker := newOCR()
	t.Cleanup(func() { worker.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	caps, err := worker.Probe(ctx, "auto")
	if err != nil || !worker.Warm() || !caps.PDF || caps.MaxImageDimension <= 0 {
		t.Fatalf("probe: %+v %v", caps, err)
	}
	if _, err := worker.Image(ctx, testOCRImage(t), "auto", true); err != nil {
		t.Fatalf("image OCR: %v", err)
	}
	var pdf strings.Builder
	pdf.WriteString("%PDF-1.4\n")
	content := "BT /F1 16 Tf 20 100 Td (Knowledge Base Test) Tj ET"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 230 150] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
	}
	offsets := make([]int, len(objects))
	for i, object := range objects {
		offsets[i] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	start := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, start)
	text, err := worker.PDF(ctx, []byte(pdf.String()), "auto", 1)
	if err != nil || !strings.Contains(strings.ToLower(text), "knowledge base test") {
		t.Fatalf("PDF OCR: %q %v", text, err)
	}
	if err := worker.Close(); err != nil || worker.Warm() {
		t.Fatalf("close: %v", err)
	}
}
