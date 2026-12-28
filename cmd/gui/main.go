package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/Vanek25/spotify-player/internal/gfx"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	windowWidth  = 480
	windowHeight = 800
)

func main() {
	runtime.LockOSThread()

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

	context, err := window.GLCreateContext()
	if err != nil {
		log.Fatal(err)
	}
	defer sdl.GLDeleteContext(context)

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

		gfx.Viewport(0, 0, w, h)
		gfx.Clear(0.055, 0.065, 0.075, 1.0)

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
			20, 500, 165, 8,
			gfx.Color{R: 0.12, G: 0.84, B: 0.38, A: 1},
		)

		renderer.End()

		textRenderer.Begin(
			float32(logicalW),
			float32(logicalH),
		)

		white := gfx.Color{R: 1, G: 1, B: 1, A: 1}
		gray := gfx.Color{R: 0.6, G: 0.65, B: 0.7, A: 1}
		green := gfx.Color{R: 0.12, G: 0.84, B: 0.38, A: 1}

		textRenderer.DrawCentered(
			"GO MUSIC PLAYER",
			20, 57, 440,
			22,
			green,
		)

		textRenderer.Draw("Tokyo Girl", 20, 457, 26, white)
		textRenderer.Draw("Milco", 20, 485, 18, gray)
		textRenderer.Draw("00:58", 20, 535, 16, gray)
		textRenderer.Draw("Привет, Ванёк!", 20, 600, 24, white)

		textRenderer.End()

		window.GLSwap()

		if !vsync {
			sdl.Delay(16)
		}
	}
}
