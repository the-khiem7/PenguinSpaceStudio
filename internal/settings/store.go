package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
)

const schemaVersion = 1

type document struct {
	Schema   int              `json:"schema"`
	Settings core.AppSettings `json:"settings"`
}

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func Defaults() core.AppSettings {
	return core.AppSettings{
		Theme:             core.ThemeSystem,
		ProjectExclusions: []string{},
	}
}

func (s *Store) Load() (core.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return core.AppSettings{}, fmt.Errorf("read application settings: %w", err)
	}

	var stored document
	if err := json.Unmarshal(data, &stored); err != nil {
		return core.AppSettings{}, fmt.Errorf("decode application settings: %w", err)
	}
	if stored.Schema != schemaVersion {
		return core.AppSettings{}, fmt.Errorf("application settings schema %d is unsupported; expected %d", stored.Schema, schemaVersion)
	}
	return Normalize(stored.Settings)
}

func (s *Store) Save(value core.AppSettings) (core.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalized, err := Normalize(value)
	if err != nil {
		return core.AppSettings{}, err
	}
	data, err := json.MarshalIndent(document{Schema: schemaVersion, Settings: normalized}, "", "  ")
	if err != nil {
		return core.AppSettings{}, fmt.Errorf("encode application settings: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return core.AppSettings{}, fmt.Errorf("create application settings directory: %w", err)
	}
	temporary, err := os.CreateTemp(dir, ".penguinspace-settings-*.tmp")
	if err != nil {
		return core.AppSettings{}, fmt.Errorf("create application settings temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	cleanup := func() { _ = os.Remove(temporaryPath) }
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		cleanup()
		return core.AppSettings{}, fmt.Errorf("protect application settings temporary file: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		cleanup()
		return core.AppSettings{}, fmt.Errorf("write application settings: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		cleanup()
		return core.AppSettings{}, fmt.Errorf("sync application settings: %w", err)
	}
	if err := temporary.Close(); err != nil {
		cleanup()
		return core.AppSettings{}, fmt.Errorf("close application settings: %w", err)
	}
	if err := replaceFile(temporaryPath, s.path); err != nil {
		cleanup()
		return core.AppSettings{}, fmt.Errorf("replace application settings: %w", err)
	}
	return normalized, nil
}

func Normalize(value core.AppSettings) (core.AppSettings, error) {
	switch value.Theme {
	case "":
		value.Theme = core.ThemeSystem
	case core.ThemeSystem, core.ThemeDark, core.ThemeLight:
	default:
		return core.AppSettings{}, fmt.Errorf("unsupported theme preference %q", value.Theme)
	}

	value.WorkspaceRoot = strings.TrimSpace(value.WorkspaceRoot)
	if len(value.ProjectExclusions) > 100 {
		return core.AppSettings{}, errors.New("at most 100 project exclusion rules may be saved")
	}
	seen := make(map[string]struct{}, len(value.ProjectExclusions))
	normalized := make([]string, 0, len(value.ProjectExclusions))
	for _, rule := range value.ProjectExclusions {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}
		if len(rule) > 1024 {
			return core.AppSettings{}, errors.New("a project exclusion rule exceeds 1024 characters")
		}
		key := strings.ToLower(rule)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, rule)
	}
	value.ProjectExclusions = normalized
	return value, nil
}
