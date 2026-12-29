
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// Maximum size of an unprocessed uploaded image.
// This is a per-file limit.
const maxImageUploadSize int64 = 32 << 20 // 32 MiB

type ImageRecordHook struct {
	processor *ImageProcessor
}

// NewImageRecordHook creates an image processing hook.
func NewImageRecordHook(
	processor *ImageProcessor,
) *ImageRecordHook {
	return &ImageRecordHook{
		processor: processor,
	}
}

// RegisterImageHooks registers image processing for both
// record creation and record updates.
//
// Call this once from pb_main.go before app.Start().
func RegisterImageHooks(
	app core.App,
	processor *ImageProcessor,
) error {
	if processor == nil {
		return fmt.Errorf("image processor is not initialized")
	}

	h := NewImageRecordHook(processor)

	app.OnRecordCreate("banners", "events").
		BindFunc(h.handleRecord)

	app.OnRecordUpdate("banners", "events").
		BindFunc(h.handleRecord)

	return nil
}

// handleRecord processes new images before PocketBase
// validates and persists the record.
func (h *ImageRecordHook) handleRecord(
	e *core.RecordEvent,
) error {
	if err := h.processRecord(e.Record); err != nil {
		e.App.Logger().Error(
			"Image processing failed",
			"collection", e.Record.Collection().Name,
			"record", e.Record.Id,
			"error", err.Error(),
		)

		return err
	}

	// Continue normal PocketBase validation and persistence.
	return e.Next()
}

// processRecord determines which image fields belong
// to the current collection.
func (h *ImageRecordHook) processRecord(
	record *core.Record,
) error {
	var fields []string

	switch record.Collection().Name {
	case "banners":
		fields = []string{
			"image",
			"imagePortrait",
		}

	case "events":
		fields = []string{
			"image",
		}

	default:
		return nil
	}

	for _, fieldName := range fields {
		if err := h.ProcessImageUpload(
			record,
			fieldName,
		); err != nil {
			return fmt.Errorf(
				"%s.%s: %w",
				record.Collection().Name,
				fieldName,
				err,
			)
		}
	}

	return nil
}

// ProcessImageUpload processes only newly uploaded files.
//
// Existing images are left untouched.
// JSON and multipart updates are both supported.
func (h *ImageRecordHook) ProcessImageUpload(
	record *core.Record,
	fieldName string,
) error {
	files := record.GetUnsavedFiles(fieldName)

	// No new upload: allow the update to continue.
	// This includes name changes, active status changes,
	// unchanged images and intentional file removal.
	if len(files) == 0 {
		return nil
	}

	if h.processor == nil {
		return fmt.Errorf("image processor is unavailable")
	}

	// Banner and event image fields are single-file fields.
	if len(files) != 1 {
		return fmt.Errorf("only one image is allowed")
	}

	uploadedFile := files[0]

	if uploadedFile == nil {
		return fmt.Errorf("uploaded image is missing")
	}

	if uploadedFile.Size > maxImageUploadSize {
		return fmt.Errorf("image exceeds the 32 MiB upload limit")
	}

	data, err := readUploadedImage(uploadedFile)
	if err != nil {
		return err
	}

	// Always validate on the server, even if the frontend
	// has already compressed the image.
	if err := h.processor.ValidateImage(
		bytes.NewReader(data),
	); err != nil {
		return fmt.Errorf("invalid image: %w", err)
	}

	var processed []byte

	switch record.Collection().Name {
	case "banners":
		processed, err = h.processBanner(
			fieldName,
			data,
		)

	case "events":
		processed, err = h.processEvent(
			fieldName,
			data,
		)

	default:
		return nil
	}

	if err != nil {
		return err
	}

	return h.replaceFile(
		record,
		fieldName,
		processed,
	)
}

// readUploadedImage reads an uploaded file with a strict
// memory limit and closes the reader when finished.
func readUploadedImage(
	file *filesystem.File,
) ([]byte, error) {
	reader, err := file.Reader.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded image: %w", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(
		io.LimitReader(reader, maxImageUploadSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read uploaded image: %w", err)
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("uploaded image is empty")
	}

	if int64(len(data)) > maxImageUploadSize {
		return nil, fmt.Errorf("image exceeds the upload limit")
	}

	return data, nil
}

// processBanner handles landscape and portrait images
// independently.
func (h *ImageRecordHook) processBanner(
	fieldName string,
	data []byte,
) ([]byte, error) {
	switch fieldName {
	case "image":
		webp, _, err := h.processor.ProcessBanner(
			bytes.NewReader(data),
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"process landscape banner: %w",
				err,
			)
		}

		return webp, nil

	case "imagePortrait":
		_, webp, err := h.processor.ProcessBanner(
			nil,
			bytes.NewReader(data),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"process portrait banner: %w",
				err,
			)
		}

		return webp, nil

	default:
		return nil, fmt.Errorf(
			"unsupported banner field: %s",
			fieldName,
		)
	}
}

// processEvent processes an event image.
func (h *ImageRecordHook) processEvent(
	fieldName string,
	data []byte,
) ([]byte, error) {
	if fieldName != "image" {
		return nil, fmt.Errorf(
			"unsupported event field: %s",
			fieldName,
		)
	}

	webp, err := h.processor.ProcessEvent(
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"process event image: %w",
			err,
		)
	}

	return webp, nil
}

// replaceFile assigns the processed WebP to the record.
//
// PocketBase handles persistence, filename generation,
// storage and replacement of the previous image.
func (h *ImageRecordHook) replaceFile(
	record *core.Record,
	fieldName string,
	data []byte,
) error {
	if len(data) == 0 {
		return fmt.Errorf("image processor returned empty output")
	}

	if http.DetectContentType(data) != "image/webp" {
		return fmt.Errorf("image processor returned invalid WebP output")
	}

	file, err := filesystem.NewFileFromBytes(
		data,
		fieldName+".webp",
	)
	if err != nil {
		return fmt.Errorf(
			"create processed WebP file: %w",
			err,
		)
	}

	record.Set(fieldName, file)

	// Do not call app.Save() here.
	// The original save operation will persist the file.
	return nil
}

