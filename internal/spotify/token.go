package spotify

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "time"
)

type Token struct {
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    TokenType    string    `json:"token_type"`
    ExpiresIn    int       `json:"expires_in"`
    Scope        string    `json:"scope"`
    ExpiresAt    time.Time `json:"expires_at"`
}

func requestToken(params url.Values) (*Token, error) {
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

    if token.AccessToken == "" || token.ExpiresIn <= 0 {
        return nil, fmt.Errorf("invalid token response")
    }

    token.ExpiresAt = time.Now().Add(
        time.Duration(token.ExpiresIn) * time.Second,
    )

    return &token, nil
}

func ExchangeCode(clientID, redirectURI, code, verifier string) (*Token, error) {
    params := url.Values{}

    params.Set("client_id", clientID)
    params.Set("grant_type", "authorization_code")
    params.Set("code", code)
    params.Set("redirect_uri", redirectURI)
    params.Set("code_verifier", verifier)

    token, err := requestToken(params)
    if err != nil {
        return nil, err
    }

    if token.RefreshToken == "" {
        return nil, fmt.Errorf("missing refresh token")
    }

    return token, nil
}

func RefreshAccessToken(clientID string, oldToken *Token) (*Token, error) {
    params := url.Values{}

    params.Set("client_id", clientID)
    params.Set("grant_type", "refresh_token")
    params.Set("refresh_token", oldToken.RefreshToken)

    token, err := requestToken(params)
    if err != nil {
        return nil, err
    }

    if token.RefreshToken == "" {
        token.RefreshToken = oldToken.RefreshToken
    }

    if token.Scope == "" {
        token.Scope = oldToken.Scope
    }

    return token, nil
}

func (token *Token) IsValid() bool {
    return token.AccessToken != "" &&
        time.Now().Add(30*time.Second).Before(token.ExpiresAt)
}