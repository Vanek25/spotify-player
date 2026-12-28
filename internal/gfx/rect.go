package gfx

/*
#cgo pkg-config: glesv2
#include <GLES2/gl2.h>
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type Color struct {
	R float32
	G float32
	B float32
	A float32
}

type RectRenderer struct {
	program C.GLuint
	vbo     C.GLuint

	uScreen C.GLint
	uRect   C.GLint
	uColor  C.GLint
}

func uniformLocation(program C.GLuint, name string) C.GLint {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	return C.glGetUniformLocation(
		program,
		(*C.GLchar)(cName),
	)
}

func NewRectRenderer() (*RectRenderer, error) {
	program, err := createProgram(
		rectVertexShader,
		rectFragmentShader,
	)
	if err != nil {
		return nil, err
	}

	renderer := &RectRenderer{
		program: program,
		uScreen: uniformLocation(program, "uScreen"),
		uRect:   uniformLocation(program, "uRect"),
		uColor:  uniformLocation(program, "uColor"),
	}

	if renderer.uScreen < 0 ||
		renderer.uRect < 0 ||
		renderer.uColor < 0 {
		renderer.Close()
		return nil, fmt.Errorf("shader uniform not found")
	}

	vertices := [...]float32{
		0, 0,
		1, 0,
		0, 1,
		1, 1,
	}

	C.glGenBuffers(1, &renderer.vbo)

	if renderer.vbo == 0 {
		renderer.Close()
		return nil, fmt.Errorf("cannot create vertex buffer")
	}

	C.glBindBuffer(C.GL_ARRAY_BUFFER, renderer.vbo)

	C.glBufferData(
		C.GL_ARRAY_BUFFER,
		C.GLsizeiptr(unsafe.Sizeof(vertices)),
		unsafe.Pointer(&vertices[0]),
		C.GL_STATIC_DRAW,
	)

	C.glBindBuffer(C.GL_ARRAY_BUFFER, 0)

	return renderer, nil
}

func (r *RectRenderer) Begin(width, height float32) {
	C.glUseProgram(r.program)

	C.glUniform2f(
		r.uScreen,
		C.GLfloat(width),
		C.GLfloat(height),
	)

	C.glBindBuffer(C.GL_ARRAY_BUFFER, r.vbo)

	C.glEnableVertexAttribArray(0)

	C.glVertexAttribPointer(
		0,
		2,
		C.GL_FLOAT,
		C.GL_FALSE,
		0,
		nil,
	)

	C.glEnable(C.GL_BLEND)
	C.glBlendFunc(
		C.GL_SRC_ALPHA,
		C.GL_ONE_MINUS_SRC_ALPHA,
	)
}

func (r *RectRenderer) Rect(x, y, w, h float32, color Color) {
	if w <= 0 || h <= 0 {
		return
	}

	C.glUniform4f(
		r.uRect,
		C.GLfloat(x),
		C.GLfloat(y),
		C.GLfloat(w),
		C.GLfloat(h),
	)

	C.glUniform4f(
		r.uColor,
		C.GLfloat(color.R),
		C.GLfloat(color.G),
		C.GLfloat(color.B),
		C.GLfloat(color.A),
	)

	C.glDrawArrays(C.GL_TRIANGLE_STRIP, 0, 4)
}

func (r *RectRenderer) End() {
	C.glDisableVertexAttribArray(0)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, 0)
	C.glUseProgram(0)
	C.glDisable(C.GL_BLEND)
}

func (r *RectRenderer) Close() {
	if r.vbo != 0 {
		C.glDeleteBuffers(1, &r.vbo)
		r.vbo = 0
	}

	if r.program != 0 {
		C.glDeleteProgram(r.program)
		r.program = 0
	}
}
