package main

import (
	"image"
	"strings"
	"testing"
)

func TestFormatFailAndCheckSizes(t *testing.T) {
	msg := formatFail("Unable to read images %v", "missing.png")
	if msg != "Unable to read images missing.png" {
		t.Errorf("formatFail() = %q, want %q", msg, "Unable to read images missing.png")
	}

	img1 := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img2 := image.NewRGBA(image.Rect(0, 0, 20, 10))
	err := checkSizes([]image.Image{img1, img2}, true)
	if err == nil || !strings.Contains(err.Error(), "20x10 expected 10x10") {
		t.Errorf("checkSizes() = %v, want size mismatch error", err)
	}
}
