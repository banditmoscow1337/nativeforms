//go:build android && cgo

package android

import (
	"fmt"
	"image"
	"runtime"
	"sync"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/render"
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

type glesImage struct {
	tex           uint32
	width, height int
	bytes         int64
	last          uint64
}

type androidGLESBackend struct {
	display uintptr
	config  uintptr
	context uintptr
	surface uintptr

	glReady       bool
	atlasProg     uint32
	imageProg     uint32
	atlasViewport int32
	imageViewport int32
	vbo           uint32
	vboCap        int
	maskTex       uint32
	atlasTex      uint32
	atlasLoaded   bool

	images               map[render.TextureKey]glesImage
	imagesDirty          bool
	usedBytes            int64
	mesh                 render.Mesh
	masks                *render.GlyphAtlas
	maskUpdates          int
	atlasOverflowedFresh bool
	pixelWidth           int
	pixelHeight          int
	serial               uint64
	stats                ui.RenderStats
}

var _ gpuBackend = (*androidGLESBackend)(nil)

func newAndroidGLESBackend() (*androidGLESBackend, error) {
	if err := loadGLESLibs(); err != nil {
		return nil, fmt.Errorf("%w: %v", render.ErrUnavailable, err)
	}
	display := eglGetDisplay(eglDefaultDisplay)
	if display == eglNoDisplay {
		return nil, fmt.Errorf("gles3: eglGetDisplay failed: %w", render.ErrUnavailable)
	}
	var major, minor int32
	if eglInitialize(display, &major, &minor) != eglTrue {
		return nil, fmt.Errorf("gles3: eglInitialize failed: %w", render.ErrUnavailable)
	}
	attribs := [...]int32{
		eglRenderableType, eglOpenGLES3Bit,
		eglSurfaceType, eglWindowBit,
		eglRedSize, 8,
		eglGreenSize, 8,
		eglBlueSize, 8,
		eglAlphaSize, 8,
		eglNone,
	}
	var config uintptr
	var numConfigs int32
	if eglChooseConfig(display, &attribs[0], &config, 1, &numConfigs) != eglTrue || numConfigs == 0 {
		eglTerminate(display)
		return nil, fmt.Errorf("gles3: no RGBA8 ES3 config: %w", render.ErrUnavailable)
	}
	ctxAttribs := [...]int32{eglContextClientVer, 3, eglNone}
	ctx := eglCreateContext(display, config, eglNoContext, &ctxAttribs[0])
	if ctx == eglNoContext {
		eglTerminate(display)
		return nil, fmt.Errorf("gles3: eglCreateContext failed: %w", render.ErrUnavailable)
	}
	return &androidGLESBackend{
		display: display,
		config:  config,
		context: ctx,
		images:  make(map[render.TextureKey]glesImage),
		masks:   render.NewGlyphAtlas(gpuAtlasSize),
	}, nil
}

func compileGLProgram(vertSrc, fragSrc string) (uint32, error) {
	compile := func(typ uint32, src string) (uint32, error) {
		sh := glCreateShader(typ)
		raw := cstr(src)
		ptr := &raw[0]
		glShaderSource(sh, 1, &ptr, nil)
		glCompileShader(sh)
		runtime.KeepAlive(raw)
		var ok int32
		glGetShaderiv(sh, glCompileStatus, &ok)
		if ok == 0 {
			glDeleteShader(sh)
			return 0, fmt.Errorf("gles3: shader compile failed (type=0x%x)", typ)
		}
		return sh, nil
	}
	vs, err := compile(glVertexShader, vertSrc)
	if err != nil {
		return 0, err
	}
	defer glDeleteShader(vs)
	fs, err := compile(glFragmentShader, fragSrc)
	if err != nil {
		return 0, err
	}
	defer glDeleteShader(fs)

	prog := glCreateProgram()
	glAttachShader(prog, vs)
	glAttachShader(prog, fs)
	glLinkProgram(prog)
	var linked int32
	glGetProgramiv(prog, glLinkStatus, &linked)
	if linked == 0 {
		glDeleteProgram(prog)
		return 0, fmt.Errorf("gles3: program link failed")
	}
	return prog, nil
}

func (b *androidGLESBackend) initGLObjects() error {
	if b.glReady {
		return nil
	}
	var err error
	b.atlasProg, err = compileGLProgram(glesVertSrc, glesAtlasFragSrc)
	if err != nil {
		return err
	}
	b.imageProg, err = compileGLProgram(glesVertSrc, glesImageFragSrc)
	if err != nil {
		return err
	}
	uVP := cstr("uViewport")
	uTex := cstr("uTex")
	b.atlasViewport = glGetUniformLocation(b.atlasProg, &uVP[0])
	b.imageViewport = glGetUniformLocation(b.imageProg, &uVP[0])
	glUseProgram(b.atlasProg)
	glUniform1i(glGetUniformLocation(b.atlasProg, &uTex[0]), 0)
	glUseProgram(b.imageProg)
	glUniform1i(glGetUniformLocation(b.imageProg, &uTex[0]), 0)
	runtime.KeepAlive(uVP)
	runtime.KeepAlive(uTex)

	glGenBuffers(1, &b.vbo)
	glGenTextures(1, &b.maskTex)
	glBindTexture(glTexture2D, b.maskTex)
	glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	glPixelStorei(glUnpackAlignment, 1)
	glTexImage2D(glTexture2D, 0, glR8, gpuAtlasSize, gpuAtlasSize, 0, glRed, glUnsignedByte, nil)
	opaque := [4]byte{255, 255, 255, 255}
	glTexSubImage2D(glTexture2D, 0, 0, 0, 2, 2, glRed, glUnsignedByte, unsafe.Pointer(&opaque[0]))
	runtime.KeepAlive(opaque)
	b.glReady = true
	return nil
}

func (b *androidGLESBackend) Kind() render.Kind           { return render.Hardware }
func (b *androidGLESBackend) BackendName() string         { return "hardware/gles3" }
func (b *androidGLESBackend) RenderStats() ui.RenderStats { return b.stats }

func (b *androidGLESBackend) SetDrawableSize(width, height int) {
	b.pixelWidth, b.pixelHeight = width, height
}

func (b *androidGLESBackend) AttachSurface(window uintptr, width, height int) error {
	if window == 0 {
		return fmt.Errorf("gles3: nil ANativeWindow")
	}
	b.DetachSurface()
	b.pixelWidth, b.pixelHeight = width, height
	surf := eglCreateWindowSurface(b.display, b.config, window, nil)
	if surf == eglNoSurface {
		return fmt.Errorf("gles3: eglCreateWindowSurface failed")
	}
	if eglMakeCurrent(b.display, surf, surf, b.context) != eglTrue {
		eglDestroySurface(b.display, surf)
		return fmt.Errorf("gles3: eglMakeCurrent failed")
	}
	eglSwapInterval(b.display, 0)
	b.surface = surf
	return b.initGLObjects()
}

func (b *androidGLESBackend) DetachSurface() {
	if b.display != eglNoDisplay {
		eglMakeCurrent(b.display, eglNoSurface, eglNoSurface, eglNoContext)
		if b.surface != eglNoSurface {
			eglDestroySurface(b.display, b.surface)
			b.surface = eglNoSurface
		}
	}
}

func (b *androidGLESBackend) uploadMasks() {
	updates := b.masks.UpdatesSince(b.maskUpdates)
	if len(updates) == 0 {
		return
	}
	glBindTexture(glTexture2D, b.maskTex)
	glPixelStorei(glUnpackAlignment, 1)
	for i := range updates {
		r, mask := updates[i].Rect, updates[i].Mask
		if r.Empty() || mask == nil {
			continue
		}
		w, h := r.Dx(), r.Dy()
		if mask.Stride == w {
			off := mask.PixOffset(mask.Rect.Min.X, mask.Rect.Min.Y)
			glTexSubImage2D(glTexture2D, 0, int32(r.Min.X), int32(r.Min.Y), int32(w), int32(h), glRed, glUnsignedByte, unsafe.Pointer(&mask.Pix[off]))
		} else {
			packed := make([]byte, w*h)
			for y := 0; y < h; y++ {
				off := mask.PixOffset(mask.Rect.Min.X, mask.Rect.Min.Y+y)
				copy(packed[y*w:(y+1)*w], mask.Pix[off:off+w])
			}
			glTexSubImage2D(glTexture2D, 0, int32(r.Min.X), int32(r.Min.Y), int32(w), int32(h), glRed, glUnsignedByte, unsafe.Pointer(&packed[0]))
			runtime.KeepAlive(packed)
		}
		b.stats.TextureUploads++
		b.stats.UploadBytes += int64(w * h)
	}
	b.maskUpdates = b.masks.UpdateCount()
}

func (b *androidGLESBackend) ensureFullAtlas() error {
	if b.atlasLoaded {
		return nil
	}
	pixels, w, h, err := imageToPremultipliedRGBA(font.Atlas())
	if err != nil {
		return err
	}
	glGenTextures(1, &b.atlasTex)
	glBindTexture(glTexture2D, b.atlasTex)
	glTexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	glPixelStorei(glUnpackAlignment, 4)
	glTexImage2D(glTexture2D, 0, glRGBA8, int32(w), int32(h), 0, glRGBA, glUnsignedByte, unsafe.Pointer(&pixels[0]))
	runtime.KeepAlive(pixels)
	b.atlasLoaded = true
	return nil
}

func (b *androidGLESBackend) imageTexture(batch render.Batch) (uint32, error) {
	if entry, ok := b.images[batch.Texture]; ok {
		entry.last = b.serial
		b.images[batch.Texture] = entry
		return entry.tex, nil
	}
	pixels, w, h, err := imageToPremultipliedRGBA(batch.Image)
	if err != nil {
		return 0, err
	}
	var tex uint32
	glGenTextures(1, &tex)
	glBindTexture(glTexture2D, tex)
	filter := glNearest
	if batch.Filter == ui.FilterBilinear {
		filter = glLinear
	}
	glTexParameteri(glTexture2D, glTextureMinFilter, filter)
	glTexParameteri(glTexture2D, glTextureMagFilter, filter)
	glTexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	glTexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	glPixelStorei(glUnpackAlignment, 4)
	glTexImage2D(glTexture2D, 0, glRGBA8, int32(w), int32(h), 0, glRGBA, glUnsignedByte, unsafe.Pointer(&pixels[0]))
	runtime.KeepAlive(pixels)
	bytes := max(int64(4096), int64(w)*int64(h)*4)
	b.images[batch.Texture] = glesImage{tex: tex, width: w, height: h, bytes: bytes, last: b.serial}
	b.usedBytes += bytes
	b.imagesDirty = true
	b.stats.TextureUploads++
	b.stats.UploadBytes += int64(w * h * 4)
	return tex, nil
}

func (b *androidGLESBackend) trimImages() {
	if !b.imagesDirty && b.usedBytes <= gpuTextureBudget {
		return
	}
	b.imagesDirty = false
	for key, item := range b.images {
		if item.last >= b.serial {
			continue
		}
		for otherKey := range b.images {
			if otherKey.ID == key.ID && otherKey.Version > key.Version {
				b.usedBytes -= item.bytes
				glDeleteTextures(1, &item.tex)
				delete(b.images, key)
				break
			}
		}
	}
	for b.usedBytes > gpuTextureBudget {
		var oldest render.TextureKey
		var found bool
		var ts uint64
		for key, item := range b.images {
			if item.last < b.serial && (!found || item.last < ts) {
				oldest, ts, found = key, item.last, true
			}
		}
		if !found {
			return
		}
		item := b.images[oldest]
		b.usedBytes -= item.bytes
		glDeleteTextures(1, &item.tex)
		delete(b.images, oldest)
	}
}

func (b *androidGLESBackend) RenderAtScale(frame ui.Frame, _ *image.RGBA, scale float32) error {
	b.stats = ui.RenderStats{}
	if b.surface == eglNoSurface || !b.glReady || frame.Width <= 0 || frame.Height <= 0 || !(scale > 0 && scale <= 8) {
		return fmt.Errorf("gles3: invalid frame or detached surface: %w", render.ErrUnavailable)
	}
	if eglMakeCurrent(b.display, b.surface, b.surface, b.context) != eglTrue {
		return fmt.Errorf("gles3: eglMakeCurrent failed: %w", render.ErrDeviceLost)
	}

	start := time.Now()
	hadPriorGlyphs := b.masks.EntryCount() > 0
	prevOverflows := b.masks.Overflows()
	mesh, err := render.BuildFrame(frame, b.mesh, b.masks)
	if err != nil {
		return err
	}
	if b.masks.Overflows() > prevOverflows && hadPriorGlyphs && !b.atlasOverflowedFresh {
		b.masks.Reset()
		b.maskUpdates = 0
		glBindTexture(glTexture2D, b.maskTex)
		glPixelStorei(glUnpackAlignment, 1)
		opaque := [4]byte{255, 255, 255, 255}
		glTexSubImage2D(glTexture2D, 0, 0, 0, 2, 2, glRed, glUnsignedByte, unsafe.Pointer(&opaque[0]))
		runtime.KeepAlive(opaque)
		prevOverflows = 0
		mesh, err = render.BuildFrame(frame, mesh, b.masks)
		if err != nil {
			return err
		}
		b.atlasOverflowedFresh = b.masks.Overflows() > 0
	} else if b.masks.Overflows() == prevOverflows {
		b.atlasOverflowedFresh = false
	}
	b.mesh = mesh
	b.stats.Build = time.Since(start)
	b.stats.Vertices = len(mesh.Vertices)
	b.stats.MaskAtlasFallbacks = b.masks.Overflows() - prevOverflows
	b.serial++

	start = time.Now()
	glBindBuffer(glArrayBuffer, b.vbo)
	bytes := len(mesh.Vertices) * int(unsafe.Sizeof(ui.Vertex{}))
	if bytes > 0 {
		if bytes > b.vboCap {
			b.vboCap = max(bytes, max(b.vboCap*2, 64<<10))
			glBufferData(glArrayBuffer, b.vboCap, nil, glStreamDraw)
		}
		glBufferSubData(glArrayBuffer, 0, bytes, unsafe.Pointer(&mesh.Vertices[0]))
		b.stats.UploadBytes += int64(bytes)
	}
	b.uploadMasks()
	b.stats.Upload = time.Since(start)

	start = time.Now()
	glViewport(0, 0, int32(b.pixelWidth), int32(b.pixelHeight))
	glClearColor(0, 0, 0, 0)
	glClear(glColorBufferBit)
	glEnable(glBlend)
	glBlendFunc(glOne, glOneMinusSrcAlpha)
	glActiveTexture(glTexture0)

	stride := int32(unsafe.Sizeof(ui.Vertex{}))
	glEnableVertexAttribArr(0)
	glVertexAttribPointer(0, 2, glFloat, 0, stride, 0)
	glEnableVertexAttribArr(1)
	glVertexAttribPointer(1, 2, glFloat, 0, stride, 8)
	glEnableVertexAttribArr(2)
	glVertexAttribPointer(2, 4, glFloat, 0, stride, 16)

	var lastProg, lastTex uint32
	drawCalls := 0
	for _, batch := range mesh.Batches {
		var prog, tex uint32
		switch batch.Texture {
		case (render.TextureKey{}):
			if batchUsesBitmapFont(mesh.Vertices, batch) {
				if err := b.ensureFullAtlas(); err != nil {
					return err
				}
				prog, tex = b.imageProg, b.atlasTex
			} else {
				prog, tex = b.atlasProg, b.maskTex
			}
		case render.MaskTexture:
			prog, tex = b.atlasProg, b.maskTex
		default:
			var err error
			tex, err = b.imageTexture(batch)
			if err != nil {
				return err
			}
			prog = b.imageProg
		}
		if prog != lastProg {
			glUseProgram(prog)
			if prog == b.atlasProg {
				glUniform2f(b.atlasViewport, float32(frame.Width), float32(frame.Height))
			} else {
				glUniform2f(b.imageViewport, float32(frame.Width), float32(frame.Height))
			}
			lastProg = prog
		}
		if tex != lastTex {
			glBindTexture(glTexture2D, tex)
			lastTex = tex
		}
		glDrawArrays(glTriangles, int32(batch.First), int32(batch.Count))
		drawCalls++
	}
	b.stats.Batches = drawCalls

	b.trimImages()
	if eglSwapBuffers(b.display, b.surface) != eglTrue {
		return fmt.Errorf("gles3: eglSwapBuffers failed: %w", render.ErrDeviceLost)
	}
	b.stats.Submit = time.Since(start)
	return nil
}

func (b *androidGLESBackend) Close() error {
	if b == nil {
		return nil
	}
	if b.display != eglNoDisplay && b.surface != eglNoSurface && b.context != eglNoContext {
		if eglMakeCurrent(b.display, b.surface, b.surface, b.context) == eglTrue {
			for k, img := range b.images {
				glDeleteTextures(1, &img.tex)
				delete(b.images, k)
			}
			if b.maskTex != 0 {
				glDeleteTextures(1, &b.maskTex)
			}
			if b.atlasTex != 0 {
				glDeleteTextures(1, &b.atlasTex)
			}
			if b.vbo != 0 {
				glDeleteBuffers(1, &b.vbo)
			}
			if b.atlasProg != 0 {
				glDeleteProgram(b.atlasProg)
			}
			if b.imageProg != 0 {
				glDeleteProgram(b.imageProg)
			}
		}
	}
	b.DetachSurface()
	if b.display != eglNoDisplay {
		if b.context != eglNoContext {
			eglDestroyContext(b.display, b.context)
			b.context = eglNoContext
		}
		eglTerminate(b.display)
		b.display = eglNoDisplay
	}
	b.glReady = false
	return nil
}
