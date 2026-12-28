package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"github.com/Vanek25/spotify-player/internal/spotify"
)

type stateEvent struct {
	state      *spotify.PlaybackState
	receivedAt time.Time
	err        error
}

type artEvent struct {
	url string
	img image.Image
	err error
}

func getCoverURL(state *spotify.PlaybackState) string {
	if state == nil || state.Item == nil ||
		state.CurrentlyPlayingType != "track" {
		return ""
	}

	images := state.Item.Album.Images

	if len(images) == 0 {
		return ""
	}

	return images[0].URL
}

func downloadCover(ctx context.Context, url string) (image.Image, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cover download: %s", resp.Status)
	}

	const maxSize = 8 * 1024 * 1024

	data, err := io.ReadAll(
		io.LimitReader(resp.Body, maxSize+1),
	)
	if err != nil {
		return nil, err
	}

	if len(data) > maxSize {
		return nil, fmt.Errorf("cover is too large")
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	if config.Width > 4096 || config.Height > 4096 {
		return nil, fmt.Errorf("cover resolution is too large")
	}

	img, _, err := image.Decode(bytes.NewReader(data))

	return img, err
}

func sendEvent(ctx context.Context, events chan<- any, event any) bool {
	select {
	case events <- event:
		return true

	case <-ctx.Done():
		return false
	}
}

func pollPlayback(
	ctx context.Context,
	client *spotify.Client,
	events chan<- any,
) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var loadedURL string

	for {
		state, err := client.GetPlaybackState()

		if !sendEvent(ctx, events, stateEvent{
			state:      state,
			receivedAt: time.Now(),
			err:        err,
		}) {
			return
		}

		if err == nil {
			url := getCoverURL(state)

			if url == "" {
				loadedURL = ""
			} else if url != loadedURL {
				img, err := downloadCover(ctx, url)

				if !sendEvent(ctx, events, artEvent{
					url: url,
					img: img,
					err: err,
				}) {
					return
				}

				if err == nil {
					loadedURL = url
				}
			}
		}

		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
		}
	}
}

func formatMs(ms int) string {
	seconds := ms / 1000

	return fmt.Sprintf(
		"%02d:%02d",
		seconds/60,
		seconds%60,
	)
}
