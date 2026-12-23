package spotify

import (
    "fmt"
    "net/http"
)

func (c *Client) GetPlaybackState() (*PlaybackState, error) {
    var playback PlaybackState

    status, err := c.request(
        http.MethodGet,
        "/me/player",
        nil,
        &playback,
    )
    if err != nil {
        return nil, err
    }

    if status == http.StatusNoContent {
        return nil, nil
    }

    return &playback, nil
}

func (c *Client) playerCommand(method, endpoint string) error {
    _, err := c.request(
        method,
        "/me/player/"+endpoint,
        nil,
        nil,
    )

    return err
}

func (c *Client) Play() error {
    return c.playerCommand(http.MethodPut, "play")
}

func (c *Client) Pause() error {
    return c.playerCommand(http.MethodPut, "pause")
}

func (c *Client) NextTrack() error {
    return c.playerCommand(http.MethodPost, "next")
}

func (c *Client) PreviousTrack() error {
    return c.playerCommand(http.MethodPost, "previous")
}

func (c *Client) SetVolume(volume int) error {
    if volume < 0 || volume > 100 {
        return fmt.Errorf("invalid volume")
    }

    playback, err := c.GetPlaybackState()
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

    return c.playerCommand(
        http.MethodPut,
        fmt.Sprintf("volume?volume_percent=%d", volume),
    )
}

func (c *Client) Seek(positionMs int) error {
    if positionMs < 0 {
        return fmt.Errorf("invalid position")
    }

    return c.playerCommand(
        http.MethodPut,
        fmt.Sprintf("seek?position_ms=%d", positionMs),
    )
}

func (c *Client) SetShuffle(enabled bool) error {
    return c.playerCommand(
        http.MethodPut,
        fmt.Sprintf("shuffle?state=%t", enabled),
    )
}

func (c *Client) SetRepeat(state string) error {
    switch state {
    case "off", "track", "context":
    default:
        return fmt.Errorf("invalid repeat state")
    }

    return c.playerCommand(
        http.MethodPut,
        "repeat?state="+state,
    )
}