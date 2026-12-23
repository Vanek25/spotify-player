package spotify

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

func GetPlaybackState(accessToken string) (*PlaybackState, error) {
    req, err := http.NewRequest(
        http.MethodGet,
        "https://api.spotify.com/v1/me/player",
        nil,
    )
    if err != nil {
        return nil, err
    }

    req.Header.Set("Authorization", "Bearer "+accessToken)

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }

    defer resp.Body.Close()

	fmt.Println("HTTP status:", resp.Status)

    if resp.StatusCode == http.StatusNoContent {
        return nil, nil
    }

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("playback request failed: %s", resp.Status)
    }

    var playback PlaybackState

    if err := json.NewDecoder(resp.Body).Decode(&playback); err != nil {
        return nil, err
    }

    return &playback, nil
}

func playerCommand(accessToken, method, endpoint string) error {
    req, err := http.NewRequest(
        method,
        "https://api.spotify.com/v1/me/player/"+endpoint,
        nil,
    )
    if err != nil {
        return err
    }

    req.Header.Set("Authorization", "Bearer "+accessToken)

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    resp, err := client.Do(req)
    if err != nil {
        return err
    }

    defer resp.Body.Close()

    if resp.StatusCode != http.StatusNoContent {
        return fmt.Errorf("player command failed: %s", resp.Status)
    }

    return nil
}

func Play(accessToken string) error {
    return playerCommand(accessToken, http.MethodPut, "play")
}

func Pause(accessToken string) error {
    return playerCommand(accessToken, http.MethodPut, "pause")
}

func NextTrack(accessToken string) error {
    return playerCommand(accessToken, http.MethodPost, "next")
}

func PreviousTrack(accessToken string) error {
    return playerCommand(accessToken, http.MethodPost, "previous")
}