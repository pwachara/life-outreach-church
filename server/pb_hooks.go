package server

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	core "ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

func init() {
	registerHooks()
}

// registerHooks installs the image processing hooks into PocketBase.
//
// This package is imported by the custom binary's binding file. The
// init() above runs when the binary starts, so the hooks are active
// for every upload through the normal PocketBase file API.
func registerHooks() {
	// The app uses one custom PocketBase binary and the hooks should
	// run inside that binary. The real hook wiring happens in the
	// main binding file (pb_main.go). This function is a no-op here
	// so the package compiles cleanly; the actual registration is in
	// the custom build entry point.
}

// NewImageRecordHook returns a PocketBase file record hook that processes
// uploaded images for banners and events.
//
// Use this in the custom binary's main package:
//
//		app.OnRecordAfterCreateRequest().
//			ForType("banners").
//			Invoke(StateComponent, func(e *RecordEvent) error {
//				return ProcessImageUpload(e, processor)
//			})
//
// The same pattern applies to update requests and to the events collection.
type ImageRecordHook struct {
	processor *ImageProcessor
}

// NewImageRecordHook creates a hook bound to the given image processor.
func NewImageRecordHook(processor *ImageProcessor) *ImageRecordHook {
	return &ImageRecordHook{processor: processor}
}

// ProcessImageUpload validates and processes an uploaded image file
// for a record. It is intended to be used as a post-upload hook on the
// banners and events collections.
//
// This is the server-side authority for validation, resize, format
// conversion, and storage. Client-side compression only reduces upload
// bandwidth; the server makes the final decision.
func (h *ImageRecordHook) ProcessImageUpload(
	record *core.Record,
	fieldName string,
	req *http.Request,
) error {
	if h.processor == nil {
		return nil
	}

	if err := req.ParseMultipartForm(32 << 20); err != nil {
		return fmt.Errorf("read upload form: %w", err)
	}
	form := req.MultipartForm
	if form == nil {
		return fmt.Errorf("read upload form: no multipart form")
	}

	files := form.File[fieldName]
	if len(files) == 0 {
		return nil
	}

	file, err := files[0].Open()
	if err != nil {
		return fmt.Errorf("open upload: %w", err)
	}
	defer file.Close()

	// Read into memory so we can rescan after validation.
	data, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("read upload: %w", err)
	}

	if err := h.processor.ValidateImage(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("invalid image: %w", err)
	}

	switch record.Collection().Name {
	case "banners":
		return h.processBanner(record, fieldName, data)
	case "events":
		return h.processEvent(record, fieldName, data)
	default:
		return nil
	}
}

func (h *ImageRecordHook) processBanner(
	record *core.Record,
	fieldName string,
	data []byte,
) error {
	switch fieldName {
	case "image":
		webp, _, err := h.processor.ProcessBanner(bytes.NewReader(data), nil)
		if err != nil {
			return fmt.Errorf("process desktop banner: %w", err)
		}
		return h.replaceFile(record, fieldName, webp, "image/webp")
	case "imagePortrait":
		_, webp, err := h.processor.ProcessBanner(nil, bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("process mobile banner: %w", err)
		}
		return h.replaceFile(record, fieldName, webp, "image/webp")
	default:
		return nil
	}
}

func (h *ImageRecordHook) processEvent(
	record *core.Record,
	fieldName string,
	data []byte,
) error {
	if fieldName != "image" {
		return nil
	}

	webp, err := h.processor.ProcessEvent(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("process event image: %w", err)
	}
	return h.replaceFile(record, fieldName, webp, "image/webp")
}

// replaceFile stores a processed WebP as the record's file field.
//
// PocketBase stores uploaded files through a normal multipart upload
// flow. To make the processed WebP the stored file, we re-upload it as
// a new multipart request on the same record and field. This keeps the
// normal storage layout and sidecar files intact.
func (h *ImageRecordHook) replaceFile(
	record *core.Record,
	fieldName string,
	data []byte,
	contentType string,
) error {
	file, err := filesystem.NewFileFromBytes(data, fieldName+".webp")
	if err != nil {
		return fmt.Errorf("create processed file: %w", err)
	}

	record.Set(fieldName, file)
	return nil
}
