// Package captchaimg draws the distorted pictures used by the join captcha.
// It only uses the standard library: a small built-in 5x7 font is scaled,
// coloured and jittered, then crossed with noise lines.
package captchaimg

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand"
	"strings"
)

const (
	// Width and Height are the size of every picture.
	Width  = 320
	Height = 110
)

var glyphs = map[rune][7]string{
	'0': {".###.", "#...#", "#..##", "#.#.#", "##..#", "#...#", ".###."},
	'1': {"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'2': {".###.", "#...#", "....#", "...#.", "..#..", ".#...", "#####"},
	'3': {".###.", "#...#", "....#", "..##.", "....#", "#...#", ".###."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {"..##.", ".#...", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "...#.", ".##.."},
	'a': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'b': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'c': {".###.", "#...#", "#....", "#....", "#....", "#...#", ".###."},
	'd': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'e': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'f': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'g': {".###.", "#...#", "#....", "#.###", "#...#", "#...#", ".###."},
	'h': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'i': {".###.", "..#..", "..#..", "..#..", "..#..", "..#..", ".###."},
	'j': {"..###", "...#.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'k': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'l': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'm': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'n': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'o': {".###.", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'p': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'r': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	's': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	't': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'u': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'v': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'w': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'x': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'z': {"#####", "....#", "...#.", "..#..", ".#...", "#....", "#####"},
	'+': {".....", "..#..", "..#..", "#####", "..#..", "..#..", "....."},
	'-': {".....", ".....", ".....", "#####", ".....", ".....", "....."},
	'=': {".....", ".....", "#####", ".....", "#####", ".....", "....."},
	'?': {".###.", "#...#", "....#", "...#.", "..#..", ".....", "..#.."},
}

var palette = []color.RGBA{
	{0x8b, 0x00, 0x20, 255}, {0x00, 0x7a, 0x33, 255}, {0x22, 0x2e, 0x8a, 255},
	{0x6b, 0x1f, 0x9e, 255}, {0xc2, 0x3b, 0x3b, 255}, {0x00, 0x8f, 0x8f, 255},
	{0x80, 0x9a, 0x1f, 255}, {0xd1, 0x1f, 0x7a, 255}, {0x20, 0x20, 0x20, 255},
}

// Has reports whether every character of text can be drawn.
func Has(text string) bool {
	for _, r := range strings.ToLower(text) {
		if r == ' ' {
			continue
		}
		if _, ok := glyphs[r]; !ok {
			return false
		}
	}
	return true
}

// Render draws text (digits, letters, + - = ?) as a JPEG. The same rng state
// always gives the same picture.
func Render(text string, rng *rand.Rand) []byte {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	runes := []rune(strings.ToLower(text))
	n := len(runes)
	if n == 0 {
		n = 1
	}
	slot := (Width - 20) / n
	for i, r := range runes {
		g, ok := glyphs[r]
		if !ok {
			continue
		}
		scale := 5 + rng.Intn(4)
		if scale*5 > slot-2 {
			scale = (slot - 2) / 5
		}
		if scale < 2 {
			scale = 2
		}
		w, h := 5*scale, 7*scale
		x0 := 10 + i*slot + rng.Intn(slot-w+1)
		y0 := (Height-h)/2 + rng.Intn(15) - 7
		col := palette[rng.Intn(len(palette))]
		shear := float64(rng.Intn(5)-2) * 0.12
		for gy, row := range g {
			for gx, c := range row {
				if c != '#' {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px := x0 + gx*scale + dx + int(shear*float64(gy*scale+dy-h/2))
						py := y0 + gy*scale + dy
						if px >= 0 && px < Width && py >= 0 && py < Height {
							img.SetRGBA(px, py, col)
						}
					}
				}
			}
		}
	}
	// a faint arc, then crossing noise lines
	arc := color.RGBA{0xe4, 0xd2, 0xe8, 255}
	for x := 0; x < Width; x++ {
		y := 18 + int(10*math.Sin(float64(x)/38.0+rng.Float64()))
		for t := 0; t < 4; t++ {
			if y+t < Height {
				img.SetRGBA(x, y+t, arc)
			}
		}
	}
	for l := 0; l < 3; l++ {
		col := palette[rng.Intn(len(palette))]
		x1, y1 := 0, rng.Intn(Height)
		x2, y2 := Width-1, rng.Intn(Height)
		steps := Width
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			x := int(float64(x1) + t*float64(x2-x1))
			y := int(float64(y1) + t*float64(y2-y1))
			img.SetRGBA(x, y, col)
			if y+1 < Height {
				img.SetRGBA(x, y+1, col)
			}
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}
