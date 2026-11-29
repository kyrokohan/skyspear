// Command media makes the recording of the game that its page on the site shows: a few
// seconds by a camp at dusk, with the comet up, as a GIF that plays over and over, and its
// first frame as a still PNG, for people who ask for less motion. It plays the game with no
// terminal, through glonk's simulated keyboard, and saves what the game draws.
//
//	go run ./cmd/media -out dist/media
//
// The same files come out every time, since the world, the place and the keys are fixed.
package main

import (
	"cmp"
	_ "embed"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"slices"

	"glonk.dev/engine"

	"github.com/kyrokohan/skyspear/internal/game"
)

// scene is the saved world the recording is played in: seed 1, eleven blocks from the fire
// of a camp, on the ninth day at a little after seven in the evening. The player has met
// every beast and the comet, so that no note of a first meeting covers the view.
//
//go:embed world.json
var scene []byte

// The frame the game is played in, and how many pixels of a picture make one pixel of its
// canvas. At 6 a cell is 6 pixels by 12, which a letter of glonk's pixel font, 5 by 7, fits
// in. 220 by 56 cells is then 1320 by 672 pixels: twice the 660 by 340 the site shows a
// game's screen at, for sharp screens.
const (
	cols, rows = 220, 56
	scale      = 6
)

// The game is played at the 30 frames a second it runs at in a terminal, and every second
// frame goes into the animation, each shown for 7 hundredths of a second.
const (
	frameTime  = 1.0 / 30
	keepEvery  = 2
	hundredths = 7
)

// picture returns the frame as an image with its text drawn as letters.
func picture(fb *engine.FrameBuffer) *image.RGBA {
	return fb.Image(engine.ImageOptions{Scale: scale, Text: true})
}

// animation gathers frames into a GIF that keeps, of every frame after the first, only the
// box of pixels that changed, with the rest of the box see-through. Most of a still view
// stays as it is from one frame to the next, so the file is a small part of the size.
//
// Each frame has a palette of its own, made from the colors it adds: a frame of the world
// has more colors than a GIF palette holds, and the next frame has others.
type animation struct {
	frames []*image.Paletted
	delays []int
	last   *image.RGBA // the frame before, to tell what changed
}

// add puts a frame at the end of the animation, to be shown for some hundredths of a second.
// A frame the same as the one before only makes that one last longer.
func (a *animation) add(frame *image.RGBA, hundredths int) {
	box := frame.Bounds()
	if a.last != nil {
		if box = changed(a.last, frame); box.Empty() {
			a.delays[len(a.delays)-1] += hundredths
			return
		}
	}
	isNew := func(x, y int) bool { return a.last == nil || frame.RGBAAt(x, y) != a.last.RGBAAt(x, y) }

	// The colors the frame adds, and how many pixels of each. The first color of the
	// palette is the see-through one.
	counts := map[color.RGBA]int{}
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if isNew(x, y) {
				counts[frame.RGBAAt(x, y)]++
			}
		}
	}
	palette := append(color.Palette{color.RGBA{}}, quantize(counts, 255)...)

	paletted := image.NewPaletted(box, palette)
	index := map[color.RGBA]uint8{} // the nearest color of the palette to each color added
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if !isNew(x, y) {
				continue
			}
			c := frame.RGBAAt(x, y)
			i, ok := index[c]
			if !ok {
				i = uint8(1 + palette[1:].Index(c))
				index[c] = i
			}
			paletted.SetColorIndex(x, y, i)
		}
	}
	a.frames = append(a.frames, paletted)
	a.delays = append(a.delays, hundredths)
	a.last = frame
}

// quantize returns at most n colors that stand for the colors counted. If there are no more
// than n, they are the colors themselves. Else the colors are cut into n boxes, each time
// cutting the box with the most pixels times the square of its widest span in two where
// half its pixels are on each side, along that channel, and each box gives the average of
// its colors (median cut).
func quantize(counts map[color.RGBA]int, n int) color.Palette {
	// In a fixed order, since a map has none, so that a frame gives the same palette every run.
	colors := make([]color.RGBA, 0, len(counts))
	for c := range counts {
		colors = append(colors, c)
	}
	key := func(c color.RGBA) uint32 { return uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A) }
	slices.SortFunc(colors, func(a, b color.RGBA) int { return cmp.Compare(key(a), key(b)) })
	pixels := func(box []color.RGBA) (sum int) {
		for _, c := range box {
			sum += counts[c]
		}
		return sum
	}
	channels := []func(color.RGBA) uint8{
		func(c color.RGBA) uint8 { return c.R },
		func(c color.RGBA) uint8 { return c.G },
		func(c color.RGBA) uint8 { return c.B },
	}

	widest := func(box []color.RGBA) (along func(color.RGBA) uint8, span int) {
		along, span = channels[0], -1
		for _, channel := range channels {
			low, high := uint8(255), uint8(0)
			for _, c := range box {
				low, high = min(low, channel(c)), max(high, channel(c))
			}
			if int(high)-int(low) > span {
				along, span = channel, int(high)-int(low)
			}
		}
		return along, span
	}

	boxes := [][]color.RGBA{colors}
	for len(boxes) < n {
		// By pixels alone, the few bright colors of a dark frame, a fire's, would share
		// one box, and come out as their average.
		cut, best := -1, 0
		for i, box := range boxes {
			_, span := widest(box)
			if score := pixels(box) * span * span; len(box) > 1 && score > best {
				cut, best = i, score
			}
		}
		if cut < 0 {
			break // every box is one color
		}
		box := boxes[cut]
		along, _ := widest(box)
		most := pixels(box)
		slices.SortStableFunc(box, func(a, b color.RGBA) int { return cmp.Compare(along(a), along(b)) })
		at, sum := 1, counts[box[0]]
		for at < len(box)-1 && 2*sum < most {
			sum += counts[box[at]]
			at++
		}
		boxes[cut] = box[:at]
		boxes = append(boxes, box[at:])
	}

	palette := make(color.Palette, len(boxes))
	for i, box := range boxes {
		var r, g, b, alpha, total int
		for _, c := range box {
			k := counts[c]
			r, g, b, alpha, total = r+k*int(c.R), g+k*int(c.G), b+k*int(c.B), alpha+k*int(c.A), total+k
		}
		mean := func(sum int) uint8 { return uint8((sum + total/2) / total) }
		palette[i] = color.RGBA{R: mean(r), G: mean(g), B: mean(b), A: mean(alpha)}
	}
	return palette
}

// finish returns the GIF of the frames added, to play over and over.
func (a *animation) finish() *gif.GIF {
	out := &gif.GIF{}
	if a.last != nil {
		out.Config = image.Config{ColorModel: a.frames[0].Palette, Width: a.last.Bounds().Dx(), Height: a.last.Bounds().Dy()}
	}
	for i, frame := range a.frames {
		out.Image = append(out.Image, frame)
		out.Delay = append(out.Delay, a.delays[i])
		out.Disposal = append(out.Disposal, gif.DisposalNone)
	}
	return out
}

// changed returns the smallest box that holds every pixel of now that is not as it was in
// before. The two are the same size.
func changed(before, now *image.RGBA) image.Rectangle {
	var box image.Rectangle
	bounds := now.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if now.RGBAAt(x, y) != before.RGBAAt(x, y) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// session is one game played with no terminal, and the animation made of it.
type session struct {
	g     *game.Game
	kb    *engine.Keyboard
	movie animation
}

// newSession opens the scene and starts playing it, in the frame the recording is made in.
// The world is opened from a folder of its own, which is not written to: the game is never
// saved.
func newSession(dir string) (*session, error) {
	if err := os.WriteFile(filepath.Join(dir, "world.json"), scene, 0o644); err != nil {
		return nil, err
	}
	g, err := game.New(game.Options{SavePath: dir})
	if err != nil {
		return nil, err
	}
	g.Resize(cols, rows)
	g.Stats(engine.Stats{FPS: 1 / frameTime}) // what a terminal would show, not 0
	g.Play()
	return &session{g: g, kb: engine.NewKeyboard()}, nil
}

// play runs one frame of the game with some keys tapped.
func (s *session) play(keys ...engine.Key) error {
	s.kb.Press(keys...)
	s.kb.Release(keys...)
	err := s.g.Update(frameTime, s.kb.Input())
	s.kb.EndFrame()
	return err
}

// shot returns what the game draws now.
func (s *session) shot() (*image.RGBA, error) {
	fb, err := engine.NewFrameBuffer(cols, rows)
	if err != nil {
		return nil, err
	}
	s.g.Draw(fb)
	return picture(fb), nil
}

// roll plays some frames, with some keys tapped in each, and puts every few of them into the
// animation.
func (s *session) roll(frames int, keys ...engine.Key) error {
	for i := range frames {
		if err := s.play(keys...); err != nil {
			return err
		}
		if i%keepEvery == keepEvery-1 {
			img, err := s.shot()
			if err != nil {
				return err
			}
			s.movie.add(img, hundredths)
		}
	}
	return nil
}

// run plays the scene and writes skyspear.gif and skyspear.png into dir. V puts the view
// behind the player's shoulder, and two seconds let the camp's people come out and the
// fire take; then four seconds are recorded. A hunter of the night comes in a second later,
// which would make the start of the loop a jump.
func run(dir string) error {
	world, err := os.MkdirTemp("", "skyspear-media-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(world)
	s, err := newSession(world)
	if err != nil {
		return err
	}
	if err := s.play('v'); err != nil {
		return err
	}
	for range 2 * 30 {
		if err := s.play(); err != nil {
			return err
		}
	}
	still, err := s.shot()
	if err != nil {
		return err
	}
	s.movie.add(still, hundredths) // the loop starts where the still stands
	if err := s.roll(4 * 30); err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := write(filepath.Join(dir, "skyspear.png"), func(f *os.File) error { return png.Encode(f, still) }); err != nil {
		return err
	}
	return write(filepath.Join(dir, "skyspear.gif"), func(f *os.File) error { return gif.EncodeAll(f, s.movie.finish()) })
}

// write makes the file at path with what encode writes to it.
func write(path string, encode func(f *os.File) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := encode(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	dir := flag.String("out", "dist/media", "the directory to write the recording into")
	flag.Parse()
	if err := run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "media:", err)
		os.Exit(1)
	}
}
