package spotify

import (
    "encoding/json"
    "os"
    "path/filepath"
	"fmt"
)

func tokenPath() (string, error) {
    configDir, err := os.UserConfigDir()
    if err != nil {
        return "", err
    }

    return filepath.Join(
        configDir,
        "spotify-player",
        "tokens.json",
    ), nil
}

func SaveToken(token *Token) error {
    path, err := tokenPath()
    if err != nil {
        return err
    }

    dir := filepath.Dir(path)

    if err := os.MkdirAll(dir, 0700); err != nil {
        return err
    }

    data, err := json.MarshalIndent(token, "", "    ")
    if err != nil {
        return err
    }

    file, err := os.CreateTemp(dir, ".tokens-*")
    if err != nil {
        return err
    }

    defer os.Remove(file.Name())

    _, err = file.Write(data)
    if err != nil {
        file.Close()
        return err
    }

    if err := file.Close(); err != nil {
        return err
    }

    return os.Rename(file.Name(), path)
}

func LoadToken() (*Token, error) {
    path, err := tokenPath()
    if err != nil {
        return nil, err
    }

    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var token Token

    if err := json.Unmarshal(data, &token); err != nil {
        return nil, err
    }

    return &token, nil
}

func EnsureToken(clientID string, token *Token) error {
    if token.IsValid() {
        return nil
    }

    if token.RefreshToken == "" {
        return fmt.Errorf("missing refresh token")
    }

    newToken, err := RefreshAccessToken(clientID, token)
    if err != nil {
        return err
    }

    *token = *newToken

    return SaveToken(token)
}