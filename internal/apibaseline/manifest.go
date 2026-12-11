// Package apibaseline defines the New Relic API compatibility artifact manifest.
package apibaseline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Manifest struct {
	BaselineID     string     `json:"baseline_id"`
	DocsRepository string     `json:"docs_repository"`
	DocsCommit     string     `json:"docs_commit"`
	RetrievedAt    time.Time  `json:"retrieved_at"`
	SourceURLs     []string   `json:"source_urls"`
	Artifacts      []Artifact `json:"artifacts"`
	SchemaEndpoint string     `json:"schema_endpoint,omitempty"`
	Region         string     `json:"region,omitempty"`
	CapturedAt     time.Time  `json:"captured_at,omitempty"`
}

type Artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func ParseManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Manifest{}, errors.New("decode manifest: multiple JSON values")
		}
		return Manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	if err := manifest.Validate(); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest %q: %w", path, err)
	}
	return ParseManifest(data)
}

func (m Manifest) Validate() error {
	if strings.TrimSpace(m.BaselineID) == "" {
		return errors.New("manifest: baseline_id is required")
	}
	if err := requireURL("docs_repository", m.DocsRepository); err != nil {
		return err
	}
	if len(m.DocsCommit) != 40 || !isHex(m.DocsCommit) {
		return errors.New("manifest: docs_commit must be a 40-character hexadecimal commit")
	}
	if m.RetrievedAt.IsZero() {
		return errors.New("manifest: retrieved_at is required")
	}
	if len(m.SourceURLs) == 0 {
		return errors.New("manifest: source_urls must contain at least one URL")
	}
	for _, source := range m.SourceURLs {
		if err := requireURL("source_urls", source); err != nil {
			return err
		}
	}
	if len(m.Artifacts) == 0 {
		return errors.New("manifest: artifacts must contain at least one artifact")
	}
	for _, artifact := range m.Artifacts {
		if err := validateArtifact(artifact); err != nil {
			return err
		}
	}
	if m.SchemaEndpoint != "" {
		if err := requireURL("schema_endpoint", m.SchemaEndpoint); err != nil {
			return err
		}
	}
	return nil
}

func VerifyChecksums(manifest Manifest, root string) error {
	if err := manifest.Validate(); err != nil {
		return err
	}
	for _, artifact := range manifest.Artifacts {
		relative := filepath.Clean(filepath.FromSlash(artifact.Path))
		if relative == "." || filepath.IsAbs(relative) || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("artifact %q is outside manifest root", artifact.Path)
		}
		file, err := os.Open(filepath.Join(root, relative))
		if err != nil {
			return fmt.Errorf("open artifact %q: %w", artifact.Path, err)
		}
		hash := sha256.New()
		_, copyErr := io.Copy(hash, file)
		closeErr := file.Close()
		if copyErr != nil {
			return fmt.Errorf("read artifact %q: %w", artifact.Path, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close artifact %q: %w", artifact.Path, closeErr)
		}
		actual := hex.EncodeToString(hash.Sum(nil))
		if !strings.EqualFold(actual, artifact.SHA256) {
			return fmt.Errorf("artifact %q checksum mismatch: want %s, got %s", artifact.Path, artifact.SHA256, actual)
		}
	}
	return nil
}

func validateArtifact(artifact Artifact) error {
	path := filepath.Clean(filepath.FromSlash(artifact.Path))
	if artifact.Path == "" || path == "." || filepath.IsAbs(path) || path == ".." || strings.HasPrefix(path, ".."+string(filepath.Separator)) {
		return fmt.Errorf("manifest: artifact path %q must be relative", artifact.Path)
	}
	if len(artifact.SHA256) != 64 || !isHex(artifact.SHA256) {
		return fmt.Errorf("manifest: artifact %q has invalid sha256", artifact.Path)
	}
	return nil
}

func requireURL(field, value string) error {
	u, err := url.ParseRequestURI(value)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("manifest: %s must be an absolute URL", field)
	}
	return nil
}

func isHex(value string) bool {
	_, err := hex.DecodeString(value)
	return err == nil
}
