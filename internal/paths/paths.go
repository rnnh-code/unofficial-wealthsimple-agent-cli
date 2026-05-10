package paths

import (
	"os"
	"path/filepath"
)

func DataDir() string {
	if override := os.Getenv("WEALTHSIMPLE_DATA_DIR"); override != "" {
		return override
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Library", "Application Support", "wealthsimple-cli")
}

func StorePath() string {
	if override := os.Getenv("WEALTHSIMPLE_DB_PATH"); override != "" {
		return override
	}
	return filepath.Join(DataDir(), "wealthsimple.db")
}
