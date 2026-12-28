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

		gfx.Viewport(0, 0, w, h)
		gfx.Clear(0.055, 0.065, 0.075, 1.0)

		window.GLSwap()

		if !vsync || w == 0 || h == 0 {
			sdl.Delay(16)
		}
	}
}
