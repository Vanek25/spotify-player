package spotify

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "time"
)

type Token struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    TokenType    string `json:"token_type"`
    ExpiresIn    int    `json:"expires_in"`
    Scope        string `json:"scope"`
}

func ExchangeCode(clientID, redirectURI, code, verifier string) (*Token, error) {
    params := url.Values{}

    params.Set("client_id", clientID)
    params.Set("grant_type", "authorization_code")
    params.Set("code", code)
    params.Set("redirect_uri", redirectURI)
    params.Set("code_verifier", verifier)

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    resp, err := client.PostForm(
        "https://accounts.spotify.com/api/token",
        params,
    )
    if err != nil {
        return nil, err
    }

    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("token request failed: %s", resp.Status)
    }

    var token Token

    if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
        return nil, err
    }

    if token.AccessToken == "" || token.RefreshToken == "" {
        return nil, fmt.Errorf("incomplete token response")
    }

    return &token, nil
}