//go:build windows

package rag

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const createNoWindow = 0x08000000
const killOnJobClose = 0x2000

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var createJob = kernel32.NewProc("CreateJobObjectW")
var setJob = kernel32.NewProc("SetInformationJobObject")
var assignJob = kernel32.NewProc("AssignProcessToJobObject")

type jobBasicLimits struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}
type jobExtendedLimits struct {
	Basic                 jobBasicLimits
	_                     [8 - unsafe.Sizeof(uintptr(0))]byte // Align IO_COUNTERS on 32-bit Windows.
	IO                    [6]uint64
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

func isReparsePoint(info os.FileInfo) bool {
	attributes, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attributes.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func isHiddenDirectory(info os.FileInfo) bool {
	attributes, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attributes.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}

type ocrRequest struct {
	ID       uint64 `json:"reqId"`
	Op       string `json:"op"`
	Language string `json:"language"`
	Image    string `json:"image,omitempty"`
	PDF      string `json:"pdf,omitempty"`
	MaxPages int    `json:"maxPages,omitempty"`
}
type ocrResponse struct {
	ID   uint64 `json:"reqId"`
	OK   bool   `json:"ok"`
	Text string `json:"text"`
	ocrCapabilities
}
type ocrProcess struct {
	cmd     *exec.Cmd
	job     syscall.Handle
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	scanner *bufio.Scanner
	wait    chan struct{}
}
type windowsOCR struct {
	gate    chan struct{}
	ctx     context.Context
	cancel  context.CancelFunc
	warm    atomic.Bool
	process *ocrProcess
	caps    ocrCapabilities
	id      uint64
}

func newOCR() localOCR {
	ctx, cancel := context.WithCancel(context.Background())
	return &windowsOCR{ctx: ctx, cancel: cancel, gate: make(chan struct{}, 1)}
}
func (w *windowsOCR) Warm() bool { return w.warm.Load() }
func (w *windowsOCR) Close() error {
	w.cancel()
	w.gate <- struct{}{}
	defer func() { <-w.gate }()
	w.stop(true)
	return nil
}

func (w *windowsOCR) Probe(ctx context.Context, lang string) (ocrCapabilities, error) {
	response, err := w.run(ctx, ocrRequest{Op: "probe", Language: lang}, false)
	return response.ocrCapabilities, err
}
func (w *windowsOCR) Image(ctx context.Context, data, lang string, warmOnly bool) (string, error) {
	response, err := w.run(ctx, ocrRequest{Op: "ocr_image", Language: lang, Image: data}, warmOnly)
	return response.Text, err
}
func (w *windowsOCR) PDF(ctx context.Context, pdfBytes []byte, lang string, pages int) (string, error) {
	if len(pdfBytes) == 0 || len(pdfBytes) > maxFileSize {
		return "", ErrLocalOCRUnavailable
	}
	response, err := w.run(ctx, ocrRequest{Op: "ocr_pdf", Language: lang, PDF: base64.StdEncoding.EncodeToString(pdfBytes), MaxPages: min(pages, maxPDFPages)}, false)
	return response.Text, err
}
func (w *windowsOCR) run(ctx context.Context, req ocrRequest, warmOnly bool) (ocrResponse, error) {
	select {
	case w.gate <- struct{}{}:
	case <-ctx.Done():
		return ocrResponse{}, ctx.Err()
	case <-w.ctx.Done():
		return ocrResponse{}, ErrClosed
	}
	defer func() { <-w.gate }()
	if w.ctx.Err() != nil {
		return ocrResponse{}, ErrClosed
	}
	if ctx.Err() != nil {
		return ocrResponse{}, ctx.Err()
	}
	if !w.Warm() {
		if warmOnly {
			return ocrResponse{}, ErrLocalOCRUnavailable
		}
		if err := w.start(); err != nil {
			return ocrResponse{}, err
		}
		probe, err := w.exchange(ctx, ocrRequest{Op: "probe", Language: req.Language})
		if err != nil {
			w.stop(false)
			return ocrResponse{}, err
		}
		w.caps = probe.ocrCapabilities
		w.warm.Store(true)
		if req.Op == "probe" {
			return probe, nil
		}
	}
	if req.Op == "ocr_image" {
		value, err := fitOCRImage(ctx, req.Image, w.caps.MaxImageDimension)
		if err != nil {
			return ocrResponse{}, err
		}
		req.Image = value
	}
	if req.Op == "ocr_pdf" && !w.caps.PDF {
		return ocrResponse{}, ErrLocalOCRUnavailable
	}
	return w.exchange(ctx, req)
}

func (w *windowsOCR) start() error {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return ErrLocalOCRUnavailable
	}
	script := make([]byte, 0, len(ocrScript)*2)
	for _, c := range []byte(ocrScript) {
		script = append(script, c, 0)
	}
	cmd := exec.Command(filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(script))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		return err
	}
	job, _, callErr := createJob.Call(0, 0)
	if job == 0 {
		stdin.Close()
		stdout.Close()
		return callErr
	}
	fail := func(err error) error {
		stdin.Close()
		stdout.Close()
		syscall.CloseHandle(syscall.Handle(job))
		return err
	}
	limits := jobExtendedLimits{Basic: jobBasicLimits{LimitFlags: killOnJobClose}}
	ok, _, callErr := setJob.Call(job, 9, uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits))
	if ok == 0 {
		return fail(callErr)
	}
	if err := cmd.Start(); err != nil {
		return fail(err)
	}
	// Open a process handle with the assign-to-job access rights.
	handle, err := syscall.OpenProcess(0x0100|0x0001, false, uint32(cmd.Process.Pid))
	if err == nil {
		ok, _, callErr = assignJob.Call(job, uintptr(handle))
		syscall.CloseHandle(handle)
		if ok == 0 {
			err = callErr
		}
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return fail(err)
	}
	p := &ocrProcess{cmd: cmd, job: syscall.Handle(job), stdin: stdin, stdout: stdout, scanner: bufio.NewScanner(stdout), wait: make(chan struct{})}
	p.scanner.Buffer(make([]byte, 64<<10), maxTextBytes*6+4096)
	w.process = p
	return nil
}

func (w *windowsOCR) exchange(ctx context.Context, req ocrRequest) (ocrResponse, error) {
	w.id++
	req.ID = w.id
	process := w.process
	type reply struct {
		value ocrResponse
		err   error
	}
	returned := make(chan reply, 1)
	go func() {
		var answer reply
		answer.err = json.NewEncoder(process.stdin).Encode(req)
		if answer.err == nil {
			if process.scanner.Scan() {
				answer.err = json.Unmarshal(process.scanner.Bytes(), &answer.value)
				if answer.err == nil && answer.value.ID != req.ID {
					answer.err = io.ErrUnexpectedEOF
				}
			} else {
				answer.err = io.ErrUnexpectedEOF
			}
		}
		returned <- answer
	}()
	select {
	case answer := <-returned:
		if answer.err != nil {
			w.stop(false)
			return ocrResponse{}, ErrLocalOCRUnavailable
		}
		if !answer.value.OK {
			return ocrResponse{}, ErrLocalOCRUnavailable
		}
		return answer.value, nil
	case <-ctx.Done():
		w.stop(false)
		<-returned
		return ocrResponse{}, ctx.Err()
	case <-w.ctx.Done():
		w.stop(false)
		<-returned
		return ocrResponse{}, ErrClosed
	}
}
func (w *windowsOCR) stop(grace bool) {
	p := w.process
	w.process = nil
	w.warm.Store(false)
	if p == nil {
		return
	}
	if !grace {
		syscall.CloseHandle(p.job)
		p.cmd.Process.Kill()
	}
	p.stdin.Close()
	go func() { p.cmd.Wait(); close(p.wait) }()
	if grace {
		timer := time.NewTimer(200 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-p.wait:
			syscall.CloseHandle(p.job)
			return
		case <-timer.C:
			syscall.CloseHandle(p.job)
			p.cmd.Process.Kill()
		}
	}
	<-p.wait
}

func fitOCRImage(ctx context.Context, data string, maxDim int) (string, error) {
	header, encoded, ok := strings.Cut(data, ",")
	if !ok || !strings.HasPrefix(header, "data:image/") || !strings.HasSuffix(header, ";base64") || len(encoded) > 4*maxFileSize/3+4 || maxDim < 1 {
		return "", ErrLocalOCRUnavailable
	}
	cfg, _, err := image.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded)))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 100_000_000 {
		return "", ErrLocalOCRUnavailable
	}
	scale := max(cfg.Width, cfg.Height)
	if scale <= maxDim {
		return data, ctx.Err()
	}
	source, _, err := image.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded)))
	if err != nil {
		return "", ErrLocalOCRUnavailable
	}
	width, height := max(1, cfg.Width*maxDim/scale), max(1, cfg.Height*maxDim/scale)
	fitted := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		for x := 0; x < width; x++ {
			fitted.Set(x, y, source.At(x*cfg.Width/width, y*cfg.Height/height))
		}
	}
	var output bytes.Buffer
	if err := png.Encode(&output, fitted); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(output.Bytes()), ctx.Err()
}
