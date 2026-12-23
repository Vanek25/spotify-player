package main

import (
    "fmt"
    "log"
    "os"

    "github.com/Vanek25/spotify-player/internal/spotify"
)

const redirectURI = "http://127.0.0.1:8080/callback"

func runCLI(accessToken string) {
    for {
        fmt.Println("\n--- SPOTIFY PLAYER ---")
        fmt.Println("[1] Play")
        fmt.Println("[2] Pause")
        fmt.Println("[3] Next track")
        fmt.Println("[4] Previous track")
        fmt.Println("[5] Current track")
        fmt.Println("[0] Exit")
        fmt.Print("Command: ")

        var cmd string
        if _, err := fmt.Scan(&cmd); err != nil {
            return
        }

        var err error

        switch cmd {
        case "1":
            err = spotify.Play(accessToken)

        case "2":
            err = spotify.Pause(accessToken)

        case "3":
            err = spotify.NextTrack(accessToken)

        case "4":
            err = spotify.PreviousTrack(accessToken)

        case "5":
            playback, playbackErr := spotify.GetPlaybackState(accessToken)
            if playbackErr != nil {
                err = playbackErr
                break
            }

            if playback == nil || playback.Item == nil {
                fmt.Println("No active playback")
                break
            }

            fmt.Println("Track:", playback.Item.Name)

            for _, artist := range playback.Item.Artists {
                fmt.Println("Artist:", artist.Name)
            }

            fmt.Println("Device:", playback.Device.Name)
            fmt.Println("Playing:", playback.IsPlaying)

        case "0":
            return

        default:
            fmt.Println("Unknown command")
            continue
        }

        if err != nil {
            fmt.Println("Error:", err)
        }
    }
}

func main() {
    clientID := os.Getenv("SPOTIFY_CLIENT_ID")

    if clientID == "" {
        log.Fatal("SPOTIFY_CLIENT_ID is not set")
    }

    session, err := spotify.NewAuthSession(clientID, redirectURI)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Open this URL in your browser:")
    fmt.Println(session.URL)

    fmt.Println("Waiting for authorization...")

    code, err := spotify.WaitForCallback(session.State)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Authorization code received!")
    fmt.Println("Code length:", len(code))

	token, err := spotify.ExchangeCode(
		clientID,
		redirectURI,
		code,
		session.Verifier,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Access token received!")
	fmt.Println("Refresh token received!")
	fmt.Println("Token type:", token.TokenType)
	fmt.Println("Expires in:", token.ExpiresIn, "seconds")
	fmt.Println("Scope:", token.Scope)

	runCLI(token.AccessToken)
}