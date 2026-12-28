package gfx

/*
#cgo pkg-config: glesv2

#include <GLES2/gl2.h>
#include <stdlib.h>

static void setShaderSource(GLuint shader, const char *source)
{
    glShaderSource(shader, 1, &source, NULL);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func Clear(r, g, b, a float32) {
	C.glClearColor(
		C.GLfloat(r),
		C.GLfloat(g),
		C.GLfloat(b),
		C.GLfloat(a),
	)

	C.glClear(C.GL_COLOR_BUFFER_BIT)
}

func Viewport(x, y, w, h int32) {
	C.glViewport(
		C.GLint(x),
		C.GLint(y),
		C.GLsizei(w),
		C.GLsizei(h),
	)
}

func Version() string {
	return C.GoString(
		(*C.char)(unsafe.Pointer(C.glGetString(C.GL_VERSION))),
	)
}

func Renderer() string {
	return C.GoString(
		(*C.char)(unsafe.Pointer(C.glGetString(C.GL_RENDERER))),
	)
}

func Vendor() string {
	return C.GoString(
		(*C.char)(unsafe.Pointer(C.glGetString(C.GL_VENDOR))),
	)
}

func compileShader(source string, shaderType C.GLenum) (C.GLuint, error) {
	shader := C.glCreateShader(shaderType)

	if shader == 0 {
		return 0, fmt.Errorf("cannot create shader")
	}

	cSource := C.CString(source)
	defer C.free(unsafe.Pointer(cSource))

	C.setShaderSource(shader, cSource)
	C.glCompileShader(shader)

	var status C.GLint

	C.glGetShaderiv(shader, C.GL_COMPILE_STATUS, &status)

	if status == C.GL_FALSE {
		var info [2048]C.GLchar

		C.glGetShaderInfoLog(
			shader,
			C.GLsizei(len(info)),
			nil,
			&info[0],
		)

		C.glDeleteShader(shader)

		return 0, fmt.Errorf(
			"shader compilation failed: %s",
			C.GoString((*C.char)(unsafe.Pointer(&info[0]))),
		)
	}

	return shader, nil
}

func createProgram(vertexSource, fragmentSource string) (C.GLuint, error) {
	vertex, err := compileShader(
		vertexSource,
		C.GL_VERTEX_SHADER,
	)
	if err != nil {
		return 0, err
	}
	defer C.glDeleteShader(vertex)

	fragment, err := compileShader(
		fragmentSource,
		C.GL_FRAGMENT_SHADER,
	)
	if err != nil {
		return 0, err
	}
	defer C.glDeleteShader(fragment)

	program := C.glCreateProgram()

	if program == 0 {
		return 0, fmt.Errorf("cannot create program")
	}

	C.glAttachShader(program, vertex)
	C.glAttachShader(program, fragment)

	name := C.CString("aPosition")
	C.glBindAttribLocation(program, 0, (*C.GLchar)(name))
	C.free(unsafe.Pointer(name))

	C.glLinkProgram(program)

	var status C.GLint

	C.glGetProgramiv(program, C.GL_LINK_STATUS, &status)

	if status == C.GL_FALSE {
		var info [2048]C.GLchar

		C.glGetProgramInfoLog(
			program,
			C.GLsizei(len(info)),
			nil,
			&info[0],
		)

		C.glDeleteProgram(program)

		return 0, fmt.Errorf(
			"program linking failed: %s",
			C.GoString((*C.char)(unsafe.Pointer(&info[0]))),
		)
	}

	return program, nil
}
