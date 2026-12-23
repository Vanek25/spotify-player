package spotify

import (
    "encoding/json"
    "fmt"
    "net/http"
)

func (c *Client) GetDevices() ([]Device, error) {
    var result struct {
        Devices []Device `json:"devices"`
    }

    _, err := c.request(
        http.MethodGet,
        "/me/player/devices",
        nil,
        &result,
    )
    if err != nil {
        return nil, err
    }

    return result.Devices, nil
}

func (c *Client) TransferPlayback(deviceID string, play bool) error {
    if deviceID == "" {
        return fmt.Errorf("invalid device ID")
    }

    payload := struct {
        DeviceIDs []string `json:"device_ids"`
        Play      bool     `json:"play"`
    }{
        DeviceIDs: []string{deviceID},
        Play:      play,
    }

    data, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = c.request(
        http.MethodPut,
        "/me/player",
        data,
        nil,
    )

    return err
}