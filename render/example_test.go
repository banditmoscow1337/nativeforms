package render_test

import (
	"fmt"
	"image"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

func ExampleFreeze() {
	frame := core.Frame{
		Width:  320,
		Height: 200,
		Commands: []core.DrawCommand{
			{
				Kind: core.CommandQuad,
				Rect: core.Rect{X: 10, Y: 10, W: 100, H: 40},
				Clip: core.Rect{W: 320, H: 200},
				Tint: core.Color{R: 1, G: 1, B: 1, A: 1},
			},
		},
	}

	first, err := render.Freeze(frame, nil)
	if err != nil {
		panic(err)
	}
	second, err := render.Freeze(frame, first)
	if err != nil {
		panic(err)
	}

	fmt.Println("size:", first.Size())
	fmt.Println("first damage:", first.Damage())
	fmt.Println("second damage empty:", second.Damage().Empty())

	// Output:
	// size: (320,200)
	// first damage: (0,0)-(320,200)
	// second damage empty: true
}

func ExampleNewTextureCache() {
	cache := render.NewTextureCache(4096)
	key := render.TextureKey{ID: 1, Version: 1}
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))

	_, hit := cache.Request(key, img, 1)
	fmt.Println("initial hit:", hit)

	uploads := cache.DrainUploads()
	fmt.Println("queued uploads:", len(uploads))
	cache.Commit(uploads[0], 42)

	handle, hit := cache.Request(key, img, 2)
	fmt.Println("cached hit:", hit, "handle:", handle)

	released := cache.Close()
	fmt.Println("released handles:", len(released))

	// Output:
	// initial hit: false
	// queued uploads: 1
	// cached hit: true handle: 42
	// released handles: 1
}
