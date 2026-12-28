package gfx

/*
#cgo pkg-config: freetype2 glesv2

#include <ft2build.h>
#include FT_FREETYPE_H
#include <GLES2/gl2.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type glyphKey struct {
	char rune
	size int
}

type glyph struct {
	texture C.GLuint

	width    float32
	height   float32
	bearingX float32
	bearingY float32
	advance  float32
}

type TextRenderer struct {
	library C.FT_Library
	face    C.FT_Face

	program C.GLuint
	vbo     C.GLuint

	uScreen  C.GLint
	uRect    C.GLint
	uColor   C.GLint
	uTexture C.GLint

	currentSize int
	cache       map[glyphKey]glyph
}

func NewTextRenderer(fontPath string) (*TextRenderer, error) {
	r := &TextRenderer{
		cache: make(map[glyphKey]glyph),
	}

	if C.FT_Init_FreeType(&r.library) != 0 {
		return nil, fmt.Errorf("FreeType initialization failed")
	}

	path := C.CString(fontPath)
	defer C.free(unsafe.Pointer(path))

	if C.FT_New_Face(r.library, path, 0, &r.face) != 0 {
		r.Close()
		return nil, fmt.Errorf("cannot load font: %s", fontPath)
	}

	program, err := createProgram(
		textVertexShader,
		textFragmentShader,
	)
	if err != nil {
		r.Close()
		return nil, err
	}

	r.program = program

	r.uScreen = uniformLocation(program, "uScreen")
	r.uRect = uniformLocation(program, "uRect")
	r.uColor = uniformLocation(program, "uColor")
	r.uTexture = uniformLocation(program, "uTexture")

	vertices := [...]float32{
		0, 0,
		1, 0,
		0, 1,
		1, 1,
	}

	C.glGenBuffers(1, &r.vbo)

	if r.vbo == 0 {
		r.Close()
		return nil, fmt.Errorf("cannot create text VBO")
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

func (r *TextRenderer) loadGlyph(char rune, size int) (glyph, error) {
	key := glyphKey{
		char: char,
		size: size,
	}

	if g, exists := r.cache[key]; exists {
		return g, nil
	}

	if r.currentSize != size {
		if C.FT_Set_Pixel_Sizes(r.face, 0, C.FT_UInt(size)) != 0 {
			return glyph{}, fmt.Errorf("cannot set font size")
		}

		r.currentSize = size
	}

	if C.FT_Load_Char(
		r.face,
		C.FT_ULong(char),
		C.FT_LOAD_RENDER|C.FT_LOAD_NO_BITMAP,
	) != 0 {
		return glyph{}, fmt.Errorf("cannot load glyph: %c", char)
	}

	slot := r.face.glyph

	g := glyph{
		width:    float32(slot.bitmap.width),
		height:   float32(slot.bitmap.rows),
		bearingX: float32(slot.bitmap_left),
		bearingY: float32(slot.bitmap_top),
		advance:  float32(slot.advance.x) / 64.0,
	}

	if g.width == 0 || g.height == 0 {
		r.cache[key] = g
		return g, nil
	}

	if slot.bitmap.pixel_mode != C.FT_PIXEL_MODE_GRAY {
		return glyph{}, fmt.Errorf("unsupported glyph pixel mode")
	}

	width := int(slot.bitmap.width)
	height := int(slot.bitmap.rows)
	pitch := int(slot.bitmap.pitch)

	pixels := make([]byte, width*height)

	for y := 0; y < height; y++ {
		row := unsafe.Slice(
			(*byte)(unsafe.Add(
				unsafe.Pointer(slot.bitmap.buffer),
				y*pitch,
			)),
			width,
		)

		copy(pixels[y*width:(y+1)*width], row)
	}

	C.glGenTextures(1, &g.texture)

	if g.texture == 0 {
		return glyph{}, fmt.Errorf("cannot create glyph texture")
	}

	C.glBindTexture(C.GL_TEXTURE_2D, g.texture)

	C.glPixelStorei(C.GL_UNPACK_ALIGNMENT, 1)

	C.glTexImage2D(
		C.GL_TEXTURE_2D,
		0,
		C.GL_ALPHA,
		C.GLsizei(width),
		C.GLsizei(height),
		0,
		C.GL_ALPHA,
		C.GL_UNSIGNED_BYTE,
		unsafe.Pointer(&pixels[0]),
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

	C.glPixelStorei(C.GL_UNPACK_ALIGNMENT, 4)

	r.cache[key] = g

	return g, nil
}

func (r *TextRenderer) Begin(width, height float32) {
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

func (r *TextRenderer) Draw(
	text string,
	x, y float32,
	size int,
	color Color,
) error {
	if size <= 0 {
		return fmt.Errorf("invalid font size")
	}

	C.glUniform4f(
		r.uColor,
		C.GLfloat(color.R),
		C.GLfloat(color.G),
		C.GLfloat(color.B),
		C.GLfloat(color.A),
	)

	for _, char := range text {
		g, err := r.loadGlyph(char, size)
		if err != nil {
			return err
		}

		if g.texture != 0 {
			C.glUniform4f(
				r.uRect,
				C.GLfloat(x+g.bearingX),
				C.GLfloat(y-g.bearingY),
				C.GLfloat(g.width),
				C.GLfloat(g.height),
			)

			C.glBindTexture(
				C.GL_TEXTURE_2D,
				g.texture,
			)

			C.glDrawArrays(
				C.GL_TRIANGLE_STRIP,
				0,
				4,
			)
		}

		x += g.advance
	}

	return nil
}

func (r *TextRenderer) End() {
	C.glDisableVertexAttribArray(0)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, 0)
	C.glBindTexture(C.GL_TEXTURE_2D, 0)
	C.glUseProgram(0)
	C.glDisable(C.GL_BLEND)
}

func (r *TextRenderer) Close() {
	for _, g := range r.cache {
		if g.texture != 0 {
			C.glDeleteTextures(1, &g.texture)
		}
	}

	clear(r.cache)

	if r.vbo != 0 {
		C.glDeleteBuffers(1, &r.vbo)
		r.vbo = 0
	}

	if r.program != 0 {
		C.glDeleteProgram(r.program)
		r.program = 0
	}

	if r.face != nil {
		C.FT_Done_Face(r.face)
		r.face = nil
	}

	if r.library != nil {
		C.FT_Done_FreeType(r.library)
		r.library = nil
	}
}

func (r *TextRenderer) MeasureText(text string, size int) (float32, error) {
	if size <= 0 {
		return 0, fmt.Errorf("invalid font size")
	}

	var width float32

	for _, char := range text {
		g, err := r.loadGlyph(char, size)
		if err != nil {
			return 0, err
		}

		width += g.advance
	}

	return width, nil
}

func (r *TextRenderer) DrawCentered(
	text string,
	x, y, w float32,
	size int,
	color Color,
) error {
	width, err := r.MeasureText(text, size)
	if err != nil {
		return err
	}

	return r.Draw(
		text,
		x+(w-width)/2,
		y,
		size,
		color,
	)
}
