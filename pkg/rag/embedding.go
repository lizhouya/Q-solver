package rag

import (
	"Q-Solver/pkg/config"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ProfileResolver func(profileID string) (config.Config, bool)

const embeddingBatch = 32
const maxVectorDimension = 8192

var embeddingHTTP = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func resolveEmbeddingEndpoint(resolve ProfileResolver, c Config) (config.Config, string, error) {
	if resolve == nil || strings.TrimSpace(c.EmbeddingModel) == "" {
		return config.Config{}, "", errors.New("embedding profile or model is unavailable")
	}
	profile, ok := resolve(c.EmbeddingProfileID)
	if !ok {
		return config.Config{}, "", errors.New("embedding profile is unavailable")
	}
	base, err := url.Parse(strings.TrimSpace(profile.BaseURL))
	if err != nil || base.Host == "" || base.User != nil || (base.Scheme != "http" && base.Scheme != "https") {
		return config.Config{}, "", errors.New("invalid embedding base URL")
	}
	endpoint, err := url.Parse(c.EmbeddingEndpointPath)
	if err != nil || endpoint.IsAbs() || endpoint.Host != "" || !strings.HasPrefix(endpoint.Path, "/") ||
		strings.HasPrefix(c.EmbeddingEndpointPath, "//") || endpoint.Fragment != "" || endpoint.RawQuery != "" {
		return config.Config{}, "", errors.New("invalid embedding endpoint path")
	}
	base.Path = strings.TrimRight(base.Path, "/") + endpoint.Path
	base.RawPath = ""
	base.RawQuery = ""
	base.Fragment = ""
	return profile, base.String(), nil
}

func embeddingVectors(ctx context.Context, resolve ProfileResolver, c Config, input []string) ([][]float32, error) {
	profile, targetURL, err := resolveEmbeddingEndpoint(resolve, c)
	if err != nil {
		return nil, err
	}
	return embeddingVectorsWithEndpoint(ctx, profile, targetURL, c.EmbeddingModel, input)
}

func embeddingVectorsWithEndpoint(ctx context.Context, profile config.Config, targetURL, model string, input []string) ([][]float32, error) {
	payload, err := json.Marshal(struct {
		Model string   `json:"model"`
		Input []string `json:"input"`
	}{model, input})
	if err != nil {
		return nil, errors.New("could not encode embeddings input")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		return nil, errors.New("could not create embeddings request")
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range profile.ExtraHeaders {
		req.Header.Set(key, value)
	}
	if profile.APIKey != "" {
		name := profile.AuthHeader
		if name == "" {
			name = "Authorization"
		}
		prefix := profile.AuthPrefix
		if profile.AuthHeader == "" && prefix == "" {
			prefix = "Bearer "
		}
		req.Header.Set(name, prefix+profile.APIKey)
	}
	response, err := embeddingHTTP.Do(req)
	if err != nil {
		return nil, errors.New("embedding request failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding server HTTP %d", response.StatusCode)
	}
	data, err := boundedRead(response.Body, 32<<20)
	if err != nil {
		return nil, errors.New("could not read embedding response")
	}
	var result struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &result) != nil || len(result.Data) != len(input) {
		return nil, errors.New("invalid embedding response")
	}
	vectors := make([][]float32, len(input))
	dim := len(result.Data[0].Embedding)
	if dim < 1 || dim > maxVectorDimension {
		return nil, errors.New("invalid embedding dimension")
	}
	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(vectors) || vectors[item.Index] != nil || len(item.Embedding) != dim {
			return nil, errors.New("embedding indices or dimensions disagree")
		}
		var norm float64
		for _, v := range item.Embedding {
			norm += float64(v) * float64(v)
		}
		if norm == 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
			return nil, errors.New("invalid embedding vector")
		}
		vectors[item.Index] = item.Embedding
	}
	return vectors, nil
}
