package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Vanek25/spotify-player/internal/spotify"
)

const redirectURI = "http://127.0.0.1:8080/callback"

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
}
