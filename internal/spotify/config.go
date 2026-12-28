package spotify

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ClientID string `json:"client_id"`
}

func LoadConfig() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(
		configDir,
		"spotify-player",
		"config.json",
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	config.ClientID = strings.TrimSpace(config.ClientID)

	if config.ClientID == "" {
		return nil, fmt.Errorf("client_id is not configured")
	}

	return &config, nil
}
