package spotify

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"
	"io"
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
    body, _ := io.ReadAll(resp.Body)

    return fmt.Errorf(
        "player command failed: %s\n%s",
        resp.Status,
        string(body),
    )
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

func SetVolume(accessToken string, volume int) error {
    if volume < 0 || volume > 100 {
        return fmt.Errorf("volume must be between 0 and 100")
    }

    playback, err := GetPlaybackState(accessToken)
    if err != nil {
        return err
    }

    if playback == nil {
        return fmt.Errorf("no active playback")
    }

    if !playback.Device.SupportsVolume {
        return fmt.Errorf(
            "volume control is not supported on %s",
            playback.Device.Name,
        )
    }

    endpoint := fmt.Sprintf("volume?volume_percent=%d", volume)

    return playerCommand(accessToken, http.MethodPut, endpoint)
}

func Seek(accessToken string, positionMs int) error {
    if positionMs < 0 {
        return fmt.Errorf("position cannot be negative")
    }

    endpoint := fmt.Sprintf("seek?position_ms=%d", positionMs)

    return playerCommand(accessToken, http.MethodPut, endpoint)
}

func SetShuffle(accessToken string, enabled bool) error {
    endpoint := fmt.Sprintf("shuffle?state=%t", enabled)

    return playerCommand(accessToken, http.MethodPut, endpoint)
}

func SetRepeat(accessToken, state string) error {
    switch state {
    case "off", "track", "context":
    default:
        return fmt.Errorf("invalid repeat state")
    }

    endpoint := "repeat?state=" + state

    return playerCommand(accessToken, http.MethodPut, endpoint)
}