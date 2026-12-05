package captchaimg

import (
	"bytes"
	"image/jpeg"
	"math/rand"
	"testing"
)

func TestRenderDecodesAtFixedSize(t *testing.T) {
	data := Render("8x6=?", rand.New(rand.NewSource(1)))
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != Width || b.Dy() != Height {
		t.Fatalf("size %v", b)
	}
}

func TestRenderIsDeterministicAndVaries(t *testing.T) {
	a := Render("27t4z6", rand.New(rand.NewSource(7)))
	b := Render("27t4z6", rand.New(rand.NewSource(7)))
	c := Render("27t4z6", rand.New(rand.NewSource(8)))
	if !bytes.Equal(a, b) {
		t.Fatal("same seed must give the same picture")
	}
	if bytes.Equal(a, c) {
		t.Fatal("different seeds must differ")
	}
}

func TestEveryCharacterDraws(t *testing.T) {
	all := "0123456789abcdefghijklmnopqrstuvwxyz+-=?"
	if !Has(all) || !Has("AbC 9") {
		t.Fatal("Has must accept the full set, any case")
	}
	if Has("é") {
		t.Fatal("Has must reject unknown characters")
	}
	if len(glyphs) != len(all) {
		t.Fatalf("glyph table has %d entries, want %d", len(glyphs), len(all))
	}
	for r, g := range glyphs {
		for _, row := range g {
			if len(row) != 5 {
				t.Fatalf("glyph %q has a row %q that is not 5 wide", r, row)
			}
		}
	}
}

func TestLongTextStillFits(t *testing.T) {
	data := Render("abcdefghij", rand.New(rand.NewSource(3)))
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
}
