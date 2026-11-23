package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"glonk.dev/engine"
)

func TestPictureWritesTheLettersOfTheFrame(t *testing.T) {
	fb, err := engine.NewFrameBuffer(4, 2)
	if err != nil {
		t.Fatalf("unable to initialize frame buffer: %v", err)
	}
	red := engine.RGB(255, 0, 0)
	fb.DrawText(1, 0, "A", red)
	fb.DrawText(2, 0, "I", red)
	img := picture(fb)

	if want := image.Rect(0, 0, 4*scale, 2*2*scale); img.Bounds() != want {
		t.Fatalf("wanted a picture of %v, got %v", want, img.Bounds())
	}
	// The pixels of each letter's cell that are red: the shape of the letter.
	shape := func(col int) (dots []image.Point) {
		for y := range 2 * scale {
			for x := range scale {
				if img.RGBAAt(col*scale+x, y) == (color.RGBA{R: 255, A: 255}) {
					dots = append(dots, image.Pt(x, y))
				}
			}
		}
		return dots
	}
	a, i := shape(1), shape(2)
	if len(a) < 10 || len(i) < 5 || len(a) == len(i) {
		t.Errorf("wanted an A and an I of different shapes in red, got %d and %d red pixels", len(a), len(i))
	}
	if left := img.RGBAAt(0, 0); left != (color.RGBA{A: 255}) {
		t.Errorf("wanted the empty cell left black, got %v", left)
	}
}

// flat returns a picture of one color.
func flat(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func TestAnimationKeepsOnlyTheBoxThatChanged(t *testing.T) {
	green, white := color.RGBA{G: 120, A: 255}, color.RGBA{R: 255, G: 255, B: 255, A: 255}
	first := flat(20, 10, green)
	second := flat(20, 10, green)
	second.SetRGBA(5, 3, white)
	second.SetRGBA(7, 4, white)

	var a animation
	a.add(first, 7)
	a.add(second, 7)
	a.add(second, 7) // nothing new: the frame before is only shown for longer
	out := a.finish()

	if len(out.Image) != 2 {
		t.Fatalf("wanted 2 frames, the third being the same as the second, got %d", len(out.Image))
	}
	if got, want := out.Image[0].Bounds(), first.Bounds(); got != want {
		t.Errorf("wanted the first frame whole, %v, got %v", want, got)
	}
	if got, want := out.Image[1].Bounds(), image.Rect(5, 3, 8, 5); got != want {
		t.Errorf("wanted the second frame to be the box that changed, %v, got %v", want, got)
	}
	if out.Delay[0] != 7 || out.Delay[1] != 14 {
		t.Errorf("wanted delays of 7 and 14 hundredths, got %v", out.Delay)
	}
	// Inside the box, a pixel that did not change shows the frame before through.
	box := out.Image[1]
	if _, _, _, alpha := box.At(6, 3).RGBA(); alpha != 0 {
		t.Errorf("wanted the unchanged pixel in the box see-through, got %v", box.At(6, 3))
	}
	if r, g, b, alpha := box.At(5, 3).RGBA(); r>>8 != 255 || g>>8 != 255 || b>>8 != 255 || alpha>>8 != 255 {
		t.Errorf("wanted the changed pixel white, got %v", box.At(5, 3))
	}
}

func TestAnimationKeepsTheColorsOfEveryFrame(t *testing.T) {
	// A first frame of 400 greens, more than one GIF palette holds, then a frame that adds
	// white: the white must not become one of the greens.
	first := image.NewRGBA(image.Rect(0, 0, 40, 10))
	for i := range 400 {
		first.SetRGBA(i%40, i/40, color.RGBA{G: uint8(50 + i/2), B: uint8(i % 2 * 9), A: 255})
	}
	second := image.NewRGBA(first.Bounds())
	copy(second.Pix, first.Pix)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	second.SetRGBA(3, 3, white)

	var a animation
	a.add(first, 7)
	a.add(second, 7)
	out := a.finish()

	if got := color.RGBAModel.Convert(out.Image[1].At(3, 3)); got != white {
		t.Errorf("wanted the new pixel white, got %v", got)
	}
	// Every green of the first frame comes out near what it was.
	for i := range 400 {
		x, y := i%40, i/40
		want := first.RGBAAt(x, y)
		got := color.RGBAModel.Convert(out.Image[0].At(x, y)).(color.RGBA)
		if d := max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)); d > 6 {
			t.Fatalf("wanted %v at (%d, %d) within 6 of what it was, got %v", want, x, y, got)
		}
	}
}

// A night: 400 dark blues on nearly every pixel, more than a GIF palette holds, and a fire
// of a few bright oranges on a few. The fire must keep its colors, not take an average of
// them with the night.
func TestAnimationKeepsTheFewBrightColorsOfADarkFrame(t *testing.T) {
	night := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := range 100 * 100 {
		night.SetRGBA(i%100, i/100, color.RGBA{R: uint8(i % 20), G: uint8(i / 20 % 20), B: uint8(40 + i%400/20), A: 255})
	}
	fire := []color.RGBA{{198, 54, 15, 255}, {228, 101, 22, 255}, {255, 214, 64, 255}, {213, 78, 19, 255}, {237, 157, 44, 255}}
	for i, c := range fire {
		for j := range 4 {
			night.SetRGBA(10*i+j, 50, c)
		}
	}

	var a animation
	a.add(night, 7)
	out := a.finish()

	for i, want := range fire {
		got := color.RGBAModel.Convert(out.Image[0].At(10*i, 50)).(color.RGBA)
		if d := max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)); d > 6 {
			t.Errorf("wanted the fire's %v within 6 of what it was, got %v", want, got)
		}
	}
}

// diff returns how far apart two channels are.
func diff(a, b uint8) int {
	return max(int(a)-int(b), int(b)-int(a))
}

// budget is the most the GIF may weigh: the site loads one for each game on its front page.
const budget = 3_000_000

func TestRunWritesTheSameRecordingEveryTime(t *testing.T) {
	read := func(dir, name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("wanted %s written: %v", name, err)
		}
		return data
	}
	one, two := t.TempDir(), t.TempDir()
	for _, dir := range []string{one, two} {
		if err := run(dir); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	for _, name := range []string{"skyspear.gif", "skyspear.png"} {
		if !bytes.Equal(read(one, name), read(two, name)) {
			t.Errorf("wanted the same %s from both runs", name)
		}
	}

	still, err := png.Decode(bytes.NewReader(read(one, "skyspear.png")))
	if err != nil {
		t.Fatalf("wanted skyspear.png to be a PNG: %v", err)
	}
	size := image.Rect(0, 0, cols*scale, rows*2*scale)
	if still.Bounds() != size {
		t.Errorf("wanted the still to be %v, got %v", size, still.Bounds())
	}

	data := read(one, "skyspear.gif")
	if len(data) > budget {
		t.Errorf("wanted the GIF under %d bytes, got %d", budget, len(data))
	}
	movie, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("wanted skyspear.gif to be a GIF: %v", err)
	}
	if movie.Config.Width != size.Dx() || movie.Config.Height != size.Dy() || movie.LoopCount != 0 {
		t.Errorf("wanted %v, played over and over, got %d by %d, loop count %d", size, movie.Config.Width, movie.Config.Height, movie.LoopCount)
	}
	shown := 0
	for _, d := range movie.Delay {
		shown += d
	}
	if len(movie.Image) < 40 || shown < 350 || shown > 500 {
		t.Errorf("wanted some 4 seconds in at least 40 frames, got %d hundredths in %d", shown, len(movie.Image))
	}
	// The loop starts where the still stands: every pixel of its first frame is near the
	// still's, but for what the palette of 255 colors makes of it.
	first, off := movie.Image[0], 0
	for y := range size.Dy() {
		for x := range size.Dx() {
			got := color.RGBAModel.Convert(first.At(x, y)).(color.RGBA)
			want := color.RGBAModel.Convert(still.At(x, y)).(color.RGBA)
			if max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)) > 24 {
				off++
			}
		}
	}
	if off > 0 {
		t.Errorf("wanted the first frame of the GIF to be the still, got %d pixels far from it", off)
	}
}
