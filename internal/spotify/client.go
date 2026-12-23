package spotify

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

const apiBaseURL = "https://api.spotify.com/v1"

type Client struct {
    clientID   string
    token      *Token
    httpClient *http.Client
}

func NewClient(clientID string, token *Token) *Client {
    return &Client{
        clientID: clientID,
        token:    token,
        httpClient: &http.Client{
            Timeout: 10 * time.Second,
        },
    }
}

func (c *Client) request(
    method, endpoint string,
    body []byte,
    result any,
) (int, error) {
    if err := EnsureToken(c.clientID, c.token); err != nil {
        return 0, err
    }

    req, err := http.NewRequest(
        method,
        apiBaseURL+endpoint,
        bytes.NewReader(body),
    )
    if err != nil {
        return 0, err
    }

    req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)

    if len(body) > 0 {
        req.Header.Set("Content-Type", "application/json")
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return 0, err
    }

    defer resp.Body.Close()

    status := resp.StatusCode

    if status < 200 || status >= 300 {
        data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

        return status, fmt.Errorf(
            "Spotify API: %s: %s",
            resp.Status,
            string(data),
        )
    }

    if status != http.StatusNoContent && result != nil {
        if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
            return status, err
        }
    }

    return status, nil
}