package gfx

/*
#cgo pkg-config: glesv2

#include <GLES2/gl2.h>
*/
import "C"

import "unsafe"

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
