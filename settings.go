package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Settings struct {
	AutoRefresh bool `json:"autoRefresh"`
}

func DefaultSettings() Settings {
	return Settings{AutoRefresh: true}
}

type SettingsStore interface {
	Load() (Settings, error)
	Save(Settings) error
}

type JSONSettingsStore struct {
	path string
}

func NewJSONSettingsStore(path string) *JSONSettingsStore {
	return &JSONSettingsStore{path: path}
}

func (s *JSONSettingsStore) Load() (Settings, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultSettings(), nil
	}
	if err != nil {
		return DefaultSettings(), err
	}
	settings := DefaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return DefaultSettings(), err
	}
	return settings, nil
}

func (s *JSONSettingsStore) Save(settings Settings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".devpilot-settings-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

type MemorySettingsStore struct {
	Settings Settings
	Loaded   bool
	LoadErr  error
	SaveErr  error
	Saves    []Settings
}

func (m *MemorySettingsStore) Load() (Settings, error) {
	if m.LoadErr != nil {
		return DefaultSettings(), m.LoadErr
	}
	if !m.Loaded && m.Settings == (Settings{}) {
		return DefaultSettings(), nil
	}
	return m.Settings, nil
}

func (m *MemorySettingsStore) Save(settings Settings) error {
	if m.SaveErr != nil {
		return m.SaveErr
	}
	m.Settings = settings
	m.Loaded = true
	m.Saves = append(m.Saves, settings)
	return nil
}
