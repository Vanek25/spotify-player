package gfx

/*
#cgo pkg-config: glesv2
#include <GLES2/gl2.h>
*/
import "C"

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"unsafe"
)

type Texture struct {
	id     C.GLuint
	Width  int
	Height int
}

func LoadTexture(path string) (*Texture, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return NewTexture(img)
}

func NewTexture(img image.Image) (*Texture, error) {
	bounds := img.Bounds()

	width := bounds.Dx()
	height := bounds.Dy()

	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid image size")
	}

	var maxSize C.GLint
	C.glGetIntegerv(C.GL_MAX_TEXTURE_SIZE, &maxSize)

	if width > int(maxSize) || height > int(maxSize) {
		return nil, fmt.Errorf("image exceeds GPU texture size")
	}

	rgba := image.NewNRGBA(
		image.Rect(0, 0, width, height),
	)

	draw.Draw(
		rgba,
		rgba.Bounds(),
		img,
		bounds.Min,
		draw.Src,
	)

	texture := &Texture{
		Width:  width,
		Height: height,
	}

	C.glGenTextures(1, &texture.id)

	if texture.id == 0 {
		return nil, fmt.Errorf("cannot create texture")
	}

	C.glBindTexture(C.GL_TEXTURE_2D, texture.id)

	C.glTexImage2D(
		C.GL_TEXTURE_2D,
		0,
		C.GL_RGBA,
		C.GLsizei(width),
		C.GLsizei(height),
		0,
		C.GL_RGBA,
		C.GL_UNSIGNED_BYTE,
		unsafe.Pointer(&rgba.Pix[0]),
	)

	C.glTexParameteri(
		C.GL_TEXTURE_2D,
		C.GL_TEXTURE_MIN_FILTER,
		C.GL_LINEAR,
	)

	C.glTexParameteri(
		C.GL_TEXTURE_2D,
		C.GL_TEXTURE_MAG_FILTER,
		C.GL_LINEAR,
	)

	C.glTexParameteri(
		C.GL_TEXTURE_2D,
		C.GL_TEXTURE_WRAP_S,
		C.GL_CLAMP_TO_EDGE,
	)

	C.glTexParameteri(
		C.GL_TEXTURE_2D,
		C.GL_TEXTURE_WRAP_T,
		C.GL_CLAMP_TO_EDGE,
	)

	C.glBindTexture(C.GL_TEXTURE_2D, 0)

	return texture, nil
}

func (t *Texture) Close() {
	if t.id != 0 {
		C.glDeleteTextures(1, &t.id)
		t.id = 0
	}
}

type TextureRenderer struct {
	program C.GLuint
	vbo     C.GLuint

	uScreen  C.GLint
	uRect    C.GLint
	uTexture C.GLint
}

func NewTextureRenderer() (*TextureRenderer, error) {
	program, err := createProgram(
		textVertexShader,
		textureFragmentShader,
	)
	if err != nil {
		return nil, err
	}

	r := &TextureRenderer{
		program:  program,
		uScreen:  uniformLocation(program, "uScreen"),
		uRect:    uniformLocation(program, "uRect"),
		uTexture: uniformLocation(program, "uTexture"),
	}

	vertices := [...]float32{
		0, 0,
		1, 0,
		0, 1,
		1, 1,
	}

	C.glGenBuffers(1, &r.vbo)

	if r.vbo == 0 {
		r.Close()
		return nil, fmt.Errorf("cannot create texture VBO")
	}

	C.glBindBuffer(C.GL_ARRAY_BUFFER, r.vbo)

	C.glBufferData(
		C.GL_ARRAY_BUFFER,
		C.GLsizeiptr(unsafe.Sizeof(vertices)),
		unsafe.Pointer(&vertices[0]),
		C.GL_STATIC_DRAW,
	)

	C.glBindBuffer(C.GL_ARRAY_BUFFER, 0)

	return r, nil
}

func (r *TextureRenderer) Begin(width, height float32) {
	C.glUseProgram(r.program)

	C.glUniform2f(
		r.uScreen,
		C.GLfloat(width),
		C.GLfloat(height),
	)

	C.glActiveTexture(C.GL_TEXTURE0)
	C.glUniform1i(r.uTexture, 0)

	C.glBindBuffer(C.GL_ARRAY_BUFFER, r.vbo)
	C.glEnableVertexAttribArray(0)

	C.glVertexAttribPointer(
		0, 2, C.GL_FLOAT,
		C.GL_FALSE, 0, nil,
	)

	C.glEnable(C.GL_BLEND)
	C.glBlendFunc(
		C.GL_SRC_ALPHA,
		C.GL_ONE_MINUS_SRC_ALPHA,
	)
}

func (r *TextureRenderer) Draw(t *Texture, x, y, w, h float32) {
	if t == nil || t.id == 0 || w <= 0 || h <= 0 {
		return
	}

	C.glUniform4f(
		r.uRect,
		C.GLfloat(x),
		C.GLfloat(y),
		C.GLfloat(w),
		C.GLfloat(h),
	)

	C.glBindTexture(C.GL_TEXTURE_2D, t.id)

	C.glDrawArrays(C.GL_TRIANGLE_STRIP, 0, 4)
}

func (r *TextureRenderer) End() {
	C.glDisableVertexAttribArray(0)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, 0)
	C.glBindTexture(C.GL_TEXTURE_2D, 0)
	C.glUseProgram(0)
	C.glDisable(C.GL_BLEND)
}

func (r *TextureRenderer) Close() {
	if r.vbo != 0 {
		C.glDeleteBuffers(1, &r.vbo)
		r.vbo = 0
	}

	if r.program != 0 {
		C.glDeleteProgram(r.program)
		r.program = 0
	}
}

func (r *TextureRenderer) DrawFit(
	t *Texture,
	x, y, w, h float32,
) {
	if t == nil || t.Width <= 0 || t.Height <= 0 {
		return
	}

	scale := min(
		w/float32(t.Width),
		h/float32(t.Height),
	)

	width := float32(t.Width) * scale
	height := float32(t.Height) * scale

	r.Draw(
		t,
		x+(w-width)/2,
		y+(h-height)/2,
		width,
		height,
	)
}
