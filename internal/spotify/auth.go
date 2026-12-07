package spotify

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
)

type AuthSession struct {
	Verifier string
	State    string
	URL      string
}

func generateCodeVerifier() (string, error) {
	buf := make([]byte, 32)

	_, err := rand.Read(buf)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func generateCodeChallenge(verifier string) string {
	data := []byte(verifier)
	hash := sha256.Sum256(data)

	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func buildAuthURL(clientID, redirectURI, challenge, state string) string {
	params := url.Values{}

	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("code_challenge", challenge)
	params.Set("state", state)
	params.Set("response_type", "code")
	params.Set("code_challenge_method", "S256")
	params.Set("scope", "user-read-playback-state user-modify-playback-state user-read-currently-playing")

	return "https://accounts.spotify.com/authorize?" + params.Encode()
}

func NewAuthSession(clientID, redirectURI string) (*AuthSession, error) {
	verifier, err := generateCodeVerifier()
	if err != nil {
		return nil, err
	}

	state, err := generateCodeVerifier()
	if err != nil {
		return nil, err
	}

	challenge := generateCodeChallenge(verifier)
	authURL := buildAuthURL(clientID, redirectURI, challenge, state)

	return &AuthSession{
		Verifier: verifier,
		State:    state,
		URL:      authURL,
	}, nil
}
