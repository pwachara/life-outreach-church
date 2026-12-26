package server_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"golang.org/x/image/webp"
	"life-outreach-church/server"
)

func TestDefaultImageProcessor(t *testing.T) {
	p := server.DefaultImageProcessor

	if p.DesktopMaxWidth != 1920 {
		t.Errorf("expected desktop max width 1920, got %d", p.DesktopMaxWidth)
	}
	if p.DesktopQuality != 82 {
		t.Errorf("expected desktop quality 82, got %d", p.DesktopQuality)
	}
	if p.EventQuality != 82 {
		t.Errorf("expected event quality 82, got %d", p.EventQuality)
	}
}

func TestProcessEventRendersWebP(t *testing.T) {
	p := server.DefaultImageProcessor

	src := newSolidImage(800, 600, color.RGBA{255, 0, 0, 255})

	out, err := p.ProcessEvent(bytes.NewReader(imageToPNG(src)))
	if err != nil {
		t.Fatalf("ProcessEvent failed: %v", err)
	}

	if len(out) == 0 {
		t.Fatal("expected non-empty webp output")
	}

	if _, err := webp.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("output is not valid webp: %v", err)
	}
}

func TestProcessBannerDesktopOnly(t *testing.T) {
	p := server.DefaultImageProcessor

	src := newSolidImage(2400, 1200, color.RGBA{0, 255, 0, 255})

	desktop, mobile, err := p.ProcessBanner(bytes.NewReader(imageToPNG(src)), nil)
	if err != nil {
		t.Fatalf("ProcessBanner failed: %v", err)
	}

	if len(desktop) == 0 {
		t.Fatal("expected desktop webp")
	}
	if len(mobile) != 0 {
		t.Fatalf("expected empty mobile when source is nil, got %d bytes", len(mobile))
	}

	if _, err := webp.Decode(bytes.NewReader(desktop)); err != nil {
		t.Fatalf("desktop output is not valid webp: %v", err)
	}
}

func TestProcessBannerDesktopAndMobile(t *testing.T) {
	p := server.DefaultImageProcessor

	desktopSrc := newSolidImage(2400, 1200, color.RGBA{0, 255, 0, 255})
	mobileSrc := newSolidImage(600, 900, color.RGBA{0, 0, 255, 255})

	desktop, mobile, err := p.ProcessBanner(bytes.NewReader(imageToPNG(desktopSrc)), bytes.NewReader(imageToPNG(mobileSrc)))
	if err != nil {
		t.Fatalf("ProcessBanner failed: %v", err)
	}

	if len(desktop) == 0 || len(mobile) == 0 {
		t.Fatal("expected both desktop and mobile webp")
	}

	if _, err := webp.Decode(bytes.NewReader(desktop)); err != nil {
		t.Fatalf("desktop webp invalid: %v", err)
	}
	if _, err := webp.Decode(bytes.NewReader(mobile)); err != nil {
		t.Fatalf("mobile webp invalid: %v", err)
	}
}

func TestValidateImageRejectsNonImage(t *testing.T) {
	p := server.DefaultImageProcessor

	err := p.ValidateImage(bytes.NewReader([]byte("not an image")))
	if err == nil {
		t.Fatal("expected error for non-image data")
	}
}

func TestValidateImageAcceptsValidImage(t *testing.T) {
	p := server.DefaultImageProcessor

	src := newSolidImage(100, 100, color.RGBA{255, 255, 255, 255})

	err := p.ValidateImage(bytes.NewReader(imageToPNG(src)))
	if err != nil {
		t.Fatalf("expected valid image to pass, got: %v", err)
	}
}

func TestCheckSizeRejectsLargeUpload(t *testing.T) {
	large := make([]byte, 11<<20)

	p := server.DefaultImageProcessor
	p.MaxUploadBytes = 10 << 20

	err := server.CheckSize(bytes.NewReader(large), p.MaxUploadBytes, "test")
	if err == nil {
		t.Fatal("expected size check to reject 11MB upload with 10MB limit")
	}
}

func TestContentTypes(t *testing.T) {
	tests := []struct {
		mime  string
		want  string
	}{
		{"image/webp", "image/webp"},
		{"IMAGE/WEBP", "image/webp"},
		{"image/avif", "image/webp"},
		{"application/octet-stream", "image/webp"},
	}

	for _, tt := range tests {
		got := server.ContentTypeForMime(tt.mime)
		if got != tt.want {
			t.Errorf("ContentTypeForMime(%q) = %q, want %q", tt.mime, got, tt.want)
		}
	}
}

func newSolidImage(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func imageToPNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
