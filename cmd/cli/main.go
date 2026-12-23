package main

import (
    "fmt"
    "log"
    "os"

    "github.com/Vanek25/spotify-player/internal/spotify"
)

const redirectURI = "http://127.0.0.1:8080/callback"

func runCLI(clientID string, token *spotify.Token) {
    for {
        fmt.Println("\n--- SPOTIFY PLAYER ---")
        fmt.Println("[1] Play")
        fmt.Println("[2] Pause")
        fmt.Println("[3] Next track")
        fmt.Println("[4] Previous track")
        fmt.Println("[5] Current track")
		fmt.Println("[6] Set volume")
		fmt.Println("[7] Seek")
		fmt.Println("[8] Shuffle")
		fmt.Println("[9] Repeat")
        fmt.Println("[0] Exit")
        fmt.Print("Command: ")

        var cmd string
        if _, err := fmt.Scan(&cmd); err != nil {
            return
        }

		if cmd == "0" {
    		return
		}

		if err := spotify.EnsureToken(clientID, token); err != nil {
			fmt.Println("Token refresh failed:", err)
			continue
		}

		accessToken := token.AccessToken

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

			fmt.Println("Volume supported:", playback.Device.SupportsVolume)
			fmt.Println("Device restricted:", playback.Device.IsRestricted)

		case "6":
			var volume int

			fmt.Print("Volume (0-100): ")
			if _, err = fmt.Scan(&volume); err == nil {
				err = spotify.SetVolume(accessToken, volume)
			}

		case "7":
			var seconds int

			fmt.Print("Position (seconds): ")
			if _, err = fmt.Scan(&seconds); err == nil {
				err = spotify.Seek(accessToken, seconds*1000)
			}

		case "8":
			var enabled bool

			fmt.Print("Shuffle (true/false): ")
			if _, err = fmt.Scan(&enabled); err == nil {
				err = spotify.SetShuffle(accessToken, enabled)
			}

		case "9":
			var state string

			fmt.Print("Repeat (off/track/context): ")
			if _, err = fmt.Scan(&state); err == nil {
				err = spotify.SetRepeat(accessToken, state)
			}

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

func authorize(clientID string) (*spotify.Token, error) {
    session, err := spotify.NewAuthSession(clientID, redirectURI)
    if err != nil {
        return nil, err
    }

    fmt.Println("Open this URL in your browser:")
    fmt.Println(session.URL)

    code, err := spotify.WaitForCallback(session.State)
    if err != nil {
        return nil, err
    }

    return spotify.ExchangeCode(
        clientID,
        redirectURI,
        code,
        session.Verifier,
    )
}

func main() {
    clientID := os.Getenv("SPOTIFY_CLIENT_ID")
    if clientID == "" {
        log.Fatal("SPOTIFY_CLIENT_ID is not set")
    }

    token, err := spotify.LoadToken()

    if os.IsNotExist(err) {
        fmt.Println("Authorization required")

        token, err = authorize(clientID)
        if err != nil {
            log.Fatal(err)
        }

        if err := spotify.SaveToken(token); err != nil {
            log.Fatal(err)
        }

        fmt.Println("Token saved successfully")

    } else if err != nil {
        log.Fatal(err)
    }

    if err := spotify.EnsureToken(clientID, token); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Connected to Spotify")

    runCLI(clientID, token)
}