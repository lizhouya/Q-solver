package rag

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type diskVectors struct {
	Model, ProfileID, EndpointPath, ResolvedEndpoint string
	Dimension                                        int
	Values                                           map[string][]float32
}

type snapshot struct {
	Generation  uint64
	UpdatedAt   time.Time
	Documents   []DocumentRecord
	Chunks      []Chunk
	ModelText   map[string]string
	vectors     diskVectors
	lexical     lexicalIndex
	ocrLanguage string
}

func hashString(s string) string { return hashBytes([]byte(s)) }
func hashBytes(b []byte) string  { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func readJSON(path string, to any) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	if err = decoder.Decode(to); err != nil {
		return err
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		return errors.New("RAG 配置包含多余的 JSON 数据")
	}
	return nil
}
func atomicWrite(dir, filename string, write func(io.Writer) error) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".rag-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = write(file)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(dir, filename))
}
func writeJSON(dir, filename string, value any) error {
	return atomicWrite(dir, filename, func(w io.Writer) error { return json.NewEncoder(w).Encode(value) })
}

const settingsFilename = "rag-settings.json"

// The shadow field ignores any legacy source list without decoding its entries.
type storedPreferences struct {
	Config
	Sources json.RawMessage `json:"sources,omitempty"`
}

func loadPreferences(dir string) (Config, error) {
	var stored storedPreferences
	err := readJSON(filepath.Join(dir, settingsFilename), &stored)
	return stored.Config, err
}

func savePreferences(dir string, cfg Config) error {
	cfg.Sources = nil
	return writeJSON(dir, settingsFilename, storedPreferences{Config: cfg})
}

func purgeIndexDir(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("清理本地索引缓存失败: %w", err)
	}
	return nil
}
