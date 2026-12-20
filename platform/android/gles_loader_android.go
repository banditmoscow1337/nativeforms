//go:build android && cgo

package android

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	eglDefaultDisplay   uintptr = 0
	eglNoContext        uintptr = 0
	eglNoDisplay        uintptr = 0
	eglNoSurface        uintptr = 0
	eglTrue             int32   = 1
	eglNone             int32   = 0x3038
	eglRedSize          int32   = 0x3024
	eglGreenSize        int32   = 0x3023
	eglBlueSize         int32   = 0x3022
	eglAlphaSize        int32   = 0x3021
	eglSurfaceType      int32   = 0x3033
	eglWindowBit        int32   = 0x0004
	eglRenderableType   int32   = 0x3040
	eglOpenGLES3Bit     int32   = 0x0040
	eglContextClientVer int32   = 0x3098

	glTriangles        uint32 = 0x0004
	glBlend            uint32 = 0x0BE2
	glOne              uint32 = 1
	glOneMinusSrcAlpha uint32 = 0x0303
	glColorBufferBit   uint32 = 0x00004000
	glArrayBuffer      uint32 = 0x8892
	glStreamDraw       uint32 = 0x88E0
	glFloat            uint32 = 0x1406
	glUnsignedByte     uint32 = 0x1401
	glTexture2D        uint32 = 0x0DE1
	glTexture0         uint32 = 0x84C0
	glTextureMinFilter uint32 = 0x2801
	glTextureMagFilter uint32 = 0x2800
	glTextureWrapS     uint32 = 0x2802
	glTextureWrapT     uint32 = 0x2803
	glNearest          int32  = 0x2600
	glLinear           int32  = 0x2601
	glClampToEdge      int32  = 0x812F
	glUnpackAlignment  uint32 = 0x0CF5
	glR8               int32  = 0x8229
	glRed              uint32 = 0x1903
	glRGBA8            int32  = 0x8058
	glRGBA             uint32 = 0x1908
	glVertexShader     uint32 = 0x8B31
	glFragmentShader   uint32 = 0x8B30
	glCompileStatus    uint32 = 0x8B81
	glLinkStatus       uint32 = 0x8B82
)

const glesVertSrc = `#version 300 es
precision highp float;
layout(location = 0) in vec2 inPos;
layout(location = 1) in vec2 inUV;
layout(location = 2) in vec4 inColor;
uniform vec2 uViewport;
out vec2 vUV;
out vec4 vColor;
void main() {
    gl_Position = vec4(inPos.x * 2.0 / uViewport.x - 1.0,
                       1.0 - inPos.y * 2.0 / uViewport.y, 0.0, 1.0);
    vUV = inUV;
    vColor = inColor;
}
`

const glesAtlasFragSrc = `#version 300 es
precision mediump float;
in vec2 vUV;
in vec4 vColor;
uniform sampler2D uTex;
out vec4 outColor;
void main() {
    float alpha = texture(uTex, vUV).r * vColor.a;
    outColor = vec4(vColor.rgb * alpha, alpha);
}
`

const glesImageFragSrc = `#version 300 es
precision mediump float;
in vec2 vUV;
in vec4 vColor;
uniform sampler2D uTex;
out vec4 outColor;
void main() {
    outColor = texture(uTex, vUV) * vColor;
}
`

var (
	glesLibOnce sync.Once
	glesLibErr  error

	eglGetDisplay          func(displayID uintptr) uintptr
	eglInitialize          func(display uintptr, major, minor *int32) int32
	eglTerminate           func(display uintptr) int32
	eglChooseConfig        func(display uintptr, attribs *int32, configs *uintptr, size int32, numConfig *int32) int32
	eglCreateContext       func(display, config, share uintptr, attribs *int32) uintptr
	eglDestroyContext      func(display, ctx uintptr) int32
	eglCreateWindowSurface func(display, config, win uintptr, attribs *int32) uintptr
	eglDestroySurface      func(display, surface uintptr) int32
	eglMakeCurrent         func(display, draw, read, ctx uintptr) int32
	eglSwapBuffers         func(display, surface uintptr) int32
	eglSwapInterval        func(display uintptr, interval int32) int32

	glViewport              func(x, y, w, h int32)
	glClearColor            func(r, g, b, a float32)
	glClear                 func(mask uint32)
	glEnable                func(cap uint32)
	glBlendFunc             func(sfactor, dfactor uint32)
	glCreateShader          func(typ uint32) uint32
	glShaderSource          func(shader uint32, count int32, str **byte, length *int32)
	glCompileShader         func(shader uint32)
	glGetShaderiv           func(shader, pname uint32, params *int32)
	glDeleteShader          func(shader uint32)
	glCreateProgram         func() uint32
	glAttachShader          func(prog, shader uint32)
	glLinkProgram           func(prog uint32)
	glGetProgramiv          func(prog, pname uint32, params *int32)
	glDeleteProgram         func(prog uint32)
	glUseProgram            func(prog uint32)
	glGetUniformLocation    func(prog uint32, name *byte) int32
	glUniform2f             func(loc int32, x, y float32)
	glUniform1i             func(loc int32, v int32)
	glGenBuffers            func(n int32, bufs *uint32)
	glDeleteBuffers         func(n int32, bufs *uint32)
	glBindBuffer            func(target, buf uint32)
	glBufferData            func(target uint32, size int, data unsafe.Pointer, usage uint32)
	glBufferSubData         func(target uint32, offset, size int, data unsafe.Pointer)
	glEnableVertexAttribArr func(index uint32)
	glVertexAttribPointer   func(index uint32, size int32, typ uint32, norm uint8, stride int32, ptr uintptr)
	glGenTextures           func(n int32, texs *uint32)
	glDeleteTextures        func(n int32, texs *uint32)
	glActiveTexture         func(tex uint32)
	glBindTexture           func(target, tex uint32)
	glTexParameteri         func(target, pname uint32, param int32)
	glPixelStorei           func(pname uint32, param int32)
	glTexImage2D            func(target uint32, level, internalFmt, w, h, border int32, format, typ uint32, data unsafe.Pointer)
	glTexSubImage2D         func(target uint32, level, x, y, w, h int32, format, typ uint32, data unsafe.Pointer)
	glDrawArrays            func(mode uint32, first, count int32)
)

func loadGLESLibs() error {
	glesLibOnce.Do(func() {
		egl, err := purego.Dlopen("libEGL.so", purego.RTLD_LAZY)
		if err != nil {
			glesLibErr = fmt.Errorf("android: dlopen libEGL.so: %w", err)
			return
		}
		gles, err := purego.Dlopen("libGLESv3.so", purego.RTLD_LAZY)
		if err != nil {
			glesLibErr = fmt.Errorf("android: dlopen libGLESv3.so: %w", err)
			return
		}
		purego.RegisterLibFunc(&eglGetDisplay, egl, "eglGetDisplay")
		purego.RegisterLibFunc(&eglInitialize, egl, "eglInitialize")
		purego.RegisterLibFunc(&eglTerminate, egl, "eglTerminate")
		purego.RegisterLibFunc(&eglChooseConfig, egl, "eglChooseConfig")
		purego.RegisterLibFunc(&eglCreateContext, egl, "eglCreateContext")
		purego.RegisterLibFunc(&eglDestroyContext, egl, "eglDestroyContext")
		purego.RegisterLibFunc(&eglCreateWindowSurface, egl, "eglCreateWindowSurface")
		purego.RegisterLibFunc(&eglDestroySurface, egl, "eglDestroySurface")
		purego.RegisterLibFunc(&eglMakeCurrent, egl, "eglMakeCurrent")
		purego.RegisterLibFunc(&eglSwapBuffers, egl, "eglSwapBuffers")
		purego.RegisterLibFunc(&eglSwapInterval, egl, "eglSwapInterval")

		purego.RegisterLibFunc(&glViewport, gles, "glViewport")
		purego.RegisterLibFunc(&glClearColor, gles, "glClearColor")
		purego.RegisterLibFunc(&glClear, gles, "glClear")
		purego.RegisterLibFunc(&glEnable, gles, "glEnable")
		purego.RegisterLibFunc(&glBlendFunc, gles, "glBlendFunc")
		purego.RegisterLibFunc(&glCreateShader, gles, "glCreateShader")
		purego.RegisterLibFunc(&glShaderSource, gles, "glShaderSource")
		purego.RegisterLibFunc(&glCompileShader, gles, "glCompileShader")
		purego.RegisterLibFunc(&glGetShaderiv, gles, "glGetShaderiv")
		purego.RegisterLibFunc(&glDeleteShader, gles, "glDeleteShader")
		purego.RegisterLibFunc(&glCreateProgram, gles, "glCreateProgram")
		purego.RegisterLibFunc(&glAttachShader, gles, "glAttachShader")
		purego.RegisterLibFunc(&glLinkProgram, gles, "glLinkProgram")
		purego.RegisterLibFunc(&glGetProgramiv, gles, "glGetProgramiv")
		purego.RegisterLibFunc(&glDeleteProgram, gles, "glDeleteProgram")
		purego.RegisterLibFunc(&glUseProgram, gles, "glUseProgram")
		purego.RegisterLibFunc(&glGetUniformLocation, gles, "glGetUniformLocation")
		purego.RegisterLibFunc(&glUniform2f, gles, "glUniform2f")
		purego.RegisterLibFunc(&glUniform1i, gles, "glUniform1i")
		purego.RegisterLibFunc(&glGenBuffers, gles, "glGenBuffers")
		purego.RegisterLibFunc(&glDeleteBuffers, gles, "glDeleteBuffers")
		purego.RegisterLibFunc(&glBindBuffer, gles, "glBindBuffer")
		purego.RegisterLibFunc(&glBufferData, gles, "glBufferData")
		purego.RegisterLibFunc(&glBufferSubData, gles, "glBufferSubData")
		purego.RegisterLibFunc(&glEnableVertexAttribArr, gles, "glEnableVertexAttribArray")
		purego.RegisterLibFunc(&glVertexAttribPointer, gles, "glVertexAttribPointer")
		purego.RegisterLibFunc(&glGenTextures, gles, "glGenTextures")
		purego.RegisterLibFunc(&glDeleteTextures, gles, "glDeleteTextures")
		purego.RegisterLibFunc(&glActiveTexture, gles, "glActiveTexture")
		purego.RegisterLibFunc(&glBindTexture, gles, "glBindTexture")
		purego.RegisterLibFunc(&glTexParameteri, gles, "glTexParameteri")
		purego.RegisterLibFunc(&glPixelStorei, gles, "glPixelStorei")
		purego.RegisterLibFunc(&glTexImage2D, gles, "glTexImage2D")
		purego.RegisterLibFunc(&glTexSubImage2D, gles, "glTexSubImage2D")
		purego.RegisterLibFunc(&glDrawArrays, gles, "glDrawArrays")
	})
	return glesLibErr
}

func cstr(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}
