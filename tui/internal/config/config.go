package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	appName = "tcgplayer-tui"
)

// getDir returns and ensures a directory for the given XDG env var and fallback.
// Using a helper removes duplication between config and cache lookups.
func getDir(envVar string, fallbackParts []string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	if base := os.Getenv(envVar); base != "" {
		dir := filepath.Join(append([]string{base}, fallbackParts...)...)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		return dir, nil
	}

	dir := filepath.Join(append([]string{home}, fallbackParts...)...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func GetConfigDir() (string, error) {
	return getDir("XDG_CONFIG_HOME", []string{".config", appName})
}

func GetConfigPath(filename string) (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filename), nil
}

func GetCacheDir() (string, error) {
	return getDir("XDG_CACHE_HOME", []string{".cache", appName})
}

func GetCachePath(filename string) (string, error) {
	dir, err := GetCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filename), nil
}

func writeJSON(path string, data interface{}) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func readJSON(path string, data interface{}) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(data)
}

func SaveConfigJSON(filename string, data interface{}) error {
	path, err := GetConfigPath(filename)
	if err != nil {
		return err
	}
	return writeJSON(path, data)
}

func LoadConfigJSON(filename string, data interface{}) error {
	path, err := GetConfigPath(filename)
	if err != nil {
		return err
	}
	return readJSON(path, data)
}

func SaveCacheJSON(filename string, data interface{}) error {
	path, err := GetCachePath(filename)
	if err != nil {
		return err
	}
	return writeJSON(path, data)
}

func LoadCacheJSON(filename string, data interface{}) error {
	path, err := GetCachePath(filename)
	if err != nil {
		return err
	}
	return readJSON(path, data)
}

func ConfigFileExists(filename string) bool {
	path, err := GetConfigPath(filename)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func CacheFileExists(filename string) bool {
	path, err := GetCachePath(filename)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
