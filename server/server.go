// Package server is the app-level customization of PocketBase for
// life-outreach-church. It provides:
//
// 1. A PocketBase main entry point that includes the app's migrations
//    and the server-side image processing hook.
// 2. A Go image processor that validates, resizes, converts, and stores
//    uploaded banner and event images as WebP.
//
// The custom binary is built with 'go build' and replaces the stock
// pocketbase.exe for this app.
package server

// Exported for use by the custom binary and tests.
var (
	// DefaultImageProcessor is the default image processor for this app.
	DefaultImageProcessor = &ImageProcessor{
		DesktopMaxWidth:  1920,
		DesktopMaxHeight: 1080,
		DesktopQuality:   82,

		MobileMaxWidth:  800,
		MobileMaxHeight: 1200,
		MobileQuality:   80,

		EventMaxWidth:  1200,
		EventMaxHeight: 900,
		EventQuality:   82,

		MaxUploadBytes: 10 << 20,

		AllowedMimeTypes: map[string]struct{}{
			"image/jpeg":   {},
			"image/png":    {},
			"image/webp":   {},
			"image/gif":    {},
			"image/bmp":    {},
			"image/avif":   {},
			"image/svg+xml": {},
		},
	}
)
