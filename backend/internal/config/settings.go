package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Settings struct {
	AdoptRoot string `json:"adoptRoot"`
}

func Path(dataDir string) string {
	return filepath.Join(dataDir, "settings.json")
}

func Load(dataDir string) (Settings, error) {
	p := Path(dataDir)
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return Settings{}, nil
		}
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

func Save(dataDir string, s Settings) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := Path(dataDir) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, Path(dataDir))
}
