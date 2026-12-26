package server

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp"
	"github.com/kolesa-team/go-webp/v2/encoder"
	webp "github.com/kolesa-team/go-webp/v2/webp"
)

// ImageProcessor validates and transforms uploaded images for this app.
//
// Rules:
//   - All outputs are WebP.
//   - Banners produce two outputs: desktop (landscape) and mobile (portrait).
//   - Events produce one responsive WebP for all screens.
//   - Input is accepted if it decodes as a supported image format.
//   - Validation and anti-abuse limits are kept minimal but effective.
type ImageProcessor struct {
	DesktopMaxWidth  int
	DesktopMaxHeight int
	DesktopQuality   int

	MobileMaxWidth  int
	MobileMaxHeight int
	MobileQuality   int

	EventMaxWidth  int
	EventMaxHeight int
	EventQuality   int

	MaxUploadBytes int64

	AllowedMimeTypes map[string]struct{}

	pool sync.Pool
}

// ProcessBanner reads an uploaded image and produces two WebP outputs.
func (p *ImageProcessor) ProcessBanner(
	desktopSrc io.Reader,
	mobileSrc io.Reader,
) (desktopWebP []byte, mobileWebP []byte, err error) {
	if desktopSrc != nil {
		data, err := p.readUpload(desktopSrc, "desktop banner")
		if err != nil {
			return nil, nil, err
		}

		dd, err := p.decodeImage(bytes.NewReader(data))
		if err != nil {
			return nil, nil, fmt.Errorf("desktop banner image: %w", err)
		}

		desktopWebP, err = p.encodeWebP(p.resizeForDesktop(dd), p.DesktopQuality)
		if err != nil {
			return nil, nil, fmt.Errorf("desktop banner webp: %w", err)
		}
	}

	if mobileSrc == nil {
		return desktopWebP, nil, nil
	}

	mobileData, err := p.readUpload(mobileSrc, "mobile banner")
	if err != nil {
		return desktopWebP, nil, fmt.Errorf("mobile banner: %w", err)
	}

	md, err := p.decodeImage(bytes.NewReader(mobileData))
	if err != nil {
		return desktopWebP, nil, fmt.Errorf("mobile banner image: %w", err)
	}

	mobileWebP, err = p.encodeWebP(p.resizeForMobile(md), p.MobileQuality)
	if err != nil {
		return desktopWebP, nil, fmt.Errorf("mobile banner webp: %w", err)
	}

	return desktopWebP, mobileWebP, nil
}

// ProcessEvent reads an uploaded image and produces one WebP output.
func (p *ImageProcessor) ProcessEvent(src io.Reader) (webp []byte, err error) {
	data, err := p.readUpload(src, "event image")
	if err != nil {
		return nil, err
	}

	d, err := p.decodeImage(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("event image: %w", err)
	}

	webp, err = p.encodeWebP(p.resizeForEvent(d), p.EventQuality)
	if err != nil {
		return nil, fmt.Errorf("event webp: %w", err)
	}

	return webp, nil
}

// decodeImage reads and decodes an image from src.
func (p *ImageProcessor) decodeImage(src io.Reader) (image.Image, error) {
	data, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	return img, nil
}

// CheckSize limits the raw upload size to reduce abuse.
func CheckSize(r io.Reader, maxBytes int64, label string) error {
	if maxBytes <= 0 {
		return nil
	}

	n, err := io.Copy(io.Discard, io.LimitReader(r, maxBytes+1))
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	if n > maxBytes {
		return fmt.Errorf("%s: too large (%d bytes, max %d)", label, n, maxBytes)
	}
	return nil
}

// readUpload reads the whole upload and enforces the configured size limit.
func (p *ImageProcessor) readUpload(r io.Reader, label string) ([]byte, error) {
	if p.MaxUploadBytes > 0 {
		limited := io.LimitReader(r, p.MaxUploadBytes+1)
		data, err := io.ReadAll(limited)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		if int64(len(data)) > p.MaxUploadBytes {
			return nil, fmt.Errorf("%s: too large (max %d bytes)", label, p.MaxUploadBytes)
		}
		return data, nil
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", label, err)
	}
	return data, nil
}

// resizeForDesktop returns an image sized for large screens.
func (p *ImageProcessor) resizeForDesktop(img image.Image) image.Image {
	return imaging.Fit(img,
		p.DesktopMaxWidth, p.DesktopMaxHeight,
		imaging.Lanczos)
}

// resizeForMobile returns an image sized for mobile screens.
func (p *ImageProcessor) resizeForMobile(img image.Image) image.Image {
	return imaging.Fit(img,
		p.MobileMaxWidth, p.MobileMaxHeight,
		imaging.Lanczos)
}

// resizeForEvent returns a single image sized for responsive display.
func (p *ImageProcessor) resizeForEvent(img image.Image) image.Image {
	return imaging.Fit(img,
		p.EventMaxWidth, p.EventMaxHeight,
		imaging.Lanczos)
}

// encodeWebP encodes an image to WebP with the given quality.
func (p *ImageProcessor) encodeWebP(img image.Image, quality int) ([]byte, error) {
	opts, err := encoder.NewLossyEncoderOptions(encoder.PresetDefault, float32(quality))
	if err != nil {
		return nil, fmt.Errorf("webp options: %w", err)
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, opts); err != nil {
		return nil, fmt.Errorf("webp encode: %w", err)
	}
	return buf.Bytes(), nil
}

// ValidateImage reports whether src is a decodable image.
func (p *ImageProcessor) ValidateImage(src io.Reader) error {
	_, err := p.decodeImage(src)
	return err
}

// ContentTypeForMime reports the webp content type for a MIME type.
func ContentTypeForMime(mime string) string {
	low := strings.ToLower(mime)
	if low == "image/webp" || strings.HasSuffix(low, "/webp") {
		return "image/webp"
	}
	return "image/webp"
}

// httpValidateHandler is a helper to validate an uploaded image.
func (p *ImageProcessor) httpValidateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := p.ValidateImage(r.Body); err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, err.Error())
		return
	}
	w.WriteHeader(http.StatusOK)
}
