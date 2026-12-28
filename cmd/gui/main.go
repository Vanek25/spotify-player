package main

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"strings"
	"time"

	"github.com/Vanek25/spotify-player/internal/gfx"
	"github.com/Vanek25/spotify-player/internal/spotify"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	windowWidth  = 480
	windowHeight = 800
)

func main() {
	runtime.LockOSThread()

	config, err := spotify.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	clientID := config.ClientID

	token, err := spotify.LoadToken()
	if err != nil {
		log.Fatal("Run the CLI to authorize first: ", err)
	}

	client := spotify.NewClient(clientID, token)

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal(err)
	}
	defer sdl.Quit()

	attributes := []struct {
		attr  sdl.GLattr
		value int
	}{
		{sdl.GL_CONTEXT_PROFILE_MASK, sdl.GL_CONTEXT_PROFILE_ES},
		{sdl.GL_CONTEXT_MAJOR_VERSION, 2},
		{sdl.GL_CONTEXT_MINOR_VERSION, 0},
		{sdl.GL_DOUBLEBUFFER, 1},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan any, 4)

	go pollPlayback(ctx, client, events)

	var playback *spotify.PlaybackState
	var receivedAt time.Time
	var playbackErr error

	var cover *gfx.Texture
	var expectedURL string

	for _, attribute := range attributes {
		if err := sdl.GLSetAttribute(
			attribute.attr,
			attribute.value,
		); err != nil {
			log.Fatal(err)
		}
	}

	window, err := sdl.CreateWindow(
		"Go Music Player",
		sdl.WINDOWPOS_CENTERED,
		sdl.WINDOWPOS_CENTERED,
		windowWidth,
		windowHeight,
		sdl.WINDOW_OPENGL|
			sdl.WINDOW_SHOWN|
			sdl.WINDOW_RESIZABLE|
			sdl.WINDOW_ALLOW_HIGHDPI,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer window.Destroy()

	glContext, err := window.GLCreateContext()
	if err != nil {
		log.Fatal(err)
	}

	defer sdl.GLDeleteContext(glContext)

	// Инициализируем рендерер
	renderer, err := gfx.NewRectRenderer()
	if err != nil {
		log.Fatal(err)
	}
	defer renderer.Close()

	textRenderer, err := gfx.NewTextRenderer(
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	)
	if err != nil {
		log.Fatal(err)
	}
	defer textRenderer.Close()

	defer func() {
		if cover != nil {
			cover.Close()
		}
	}()

	textureRenderer, err := gfx.NewTextureRenderer()
	if err != nil {
		log.Fatal(err)
	}
	defer textureRenderer.Close()

	vsync := sdl.GLSetSwapInterval(1) == nil

	fmt.Println("OpenGL:", gfx.Version())
	fmt.Println("Renderer:", gfx.Renderer())
	fmt.Println("Vendor:", gfx.Vendor())
	fmt.Println("VSync:", vsync)

	running := true

	for running {
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch e := event.(type) {

			case *sdl.QuitEvent:
				running = false

			case *sdl.KeyboardEvent:
				if e.Type == sdl.KEYDOWN &&
					e.Keysym.Sym == sdl.K_ESCAPE {
					running = false
				}
			}
		}

		select {
		case event := <-events:
			switch e := event.(type) {

			case stateEvent:
				playbackErr = e.err

				if e.err == nil {
					playback = e.state
					receivedAt = e.receivedAt

					url := getCoverURL(playback)

					if url != expectedURL {
						expectedURL = url

						if cover != nil {
							cover.Close()
							cover = nil
						}
					}
				}

			case artEvent:
				if e.err != nil {
					log.Println(e.err)

				} else if e.url == expectedURL {
					texture, err := gfx.NewTexture(e.img)
					if err != nil {
						log.Println(err)
					} else {
						if cover != nil {
							cover.Close()
						}

						cover = texture
					}
				}
			}

		default:
		}

		if !running {
			break
		}

		w, h := window.GLGetDrawableSize()
		logicalW, logicalH := window.GetSize()

		if w <= 0 || h <= 0 ||
			logicalW <= 0 || logicalH <= 0 {
			sdl.Delay(16)
			continue
		}

		// Подготавливаем данные для отрисовки

		title := "No active playback"
		artist := ""
		device := ""

		progress := 0
		duration := 0

		if playback != nil &&
			playback.Item != nil &&
			playback.CurrentlyPlayingType == "track" {

			title = playback.Item.Name
			device = playback.Device.Name
			duration = playback.Item.DurationMs

			var artists []string

			for _, a := range playback.Item.Artists {
				artists = append(artists, a.Name)
			}

			artist = strings.Join(artists, ", ")

			if playback.ProgressMs != nil {
				progress = *playback.ProgressMs

				if playback.IsPlaying && playbackErr == nil {
					progress += int(
						time.Since(receivedAt).Milliseconds(),
					)
				}

				progress = max(0, min(progress, duration))
			}
		}

		var ratio float32

		if duration > 0 {
			ratio = float32(progress) / float32(duration)
		}

		// Цветовая палитра

		white := gfx.Color{R: 1, G: 1, B: 1, A: 1}
		gray := gfx.Color{R: 0.6, G: 0.65, B: 0.7, A: 1}
		green := gfx.Color{R: 0.12, G: 0.84, B: 0.38, A: 1}

		// Очистка framebuffer

		gfx.Viewport(0, 0, w, h)
		gfx.Clear(0.055, 0.065, 0.075, 1.0)

		// Отрисовка примитивов

		renderer.Begin(float32(logicalW), float32(logicalH))

		renderer.Rect(
			20, 20, 440, 60,
			gfx.Color{R: 0.12, G: 0.14, B: 0.17, A: 1},
		)

		renderer.Rect(
			80, 110, 320, 320,
			gfx.Color{R: 0.18, G: 0.21, B: 0.25, A: 1},
		)

		renderer.Rect(
			20, 500, 440, 8,
			gfx.Color{R: 0.25, G: 0.28, B: 0.32, A: 1},
		)

		renderer.Rect(
			20, 500, 440*ratio, 8,
			green,
		)

		renderer.End()

		// Отрисовка обложки

		textureRenderer.Begin(
			float32(logicalW),
			float32(logicalH),
		)

		textureRenderer.DrawFit(
			cover,
			80, 110,
			320, 320,
		)

		textureRenderer.End()

		// Отрисовка текста

		textRenderer.Begin(
			float32(logicalW),
			float32(logicalH),
		)

		textRenderer.DrawCentered(
			"GO MUSIC PLAYER",
			20, 57, 440,
			22,
			green,
		)

		textRenderer.Draw(title, 20, 457, 26, white)
		textRenderer.Draw(artist, 20, 485, 18, gray)

		textRenderer.Draw(
			formatMs(progress),
			20, 535, 16, gray,
		)

		textRenderer.Draw(
			formatMs(duration),
			405, 535, 16, gray,
		)

		textRenderer.Draw(
			device,
			20, 600, 20, green,
		)

		textRenderer.End()

		// Вывод готового кадра

		window.GLSwap()

		if !vsync {
			sdl.Delay(16)
		}
	}
}
