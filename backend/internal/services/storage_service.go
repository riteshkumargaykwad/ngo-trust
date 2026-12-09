package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/trust-ngo/backend/internal/providers/storage"
	"github.com/trust-ngo/backend/internal/utils"
)

// StoredFile is the result of a validated upload.
type StoredFile struct {
	Key    string
	MIME   string
	SHA256 string
	Size   int64
}

// FileService validates uploads and stores them through the storage provider (NFR-S4).
// A file is accepted only if its real content is a PDF, JPG or PNG within the size limit.
type FileService struct {
	store storage.Provider
	max   int64
}

func NewFileService(store storage.Provider, maxBytes int64) *FileService {
	if maxBytes <= 0 {
		maxBytes = utils.MaxUploadBytes
	}
	return &FileService{store: store, max: maxBytes}
}

// Store validates and saves data in folder. imagesOnly restricts it to JPG and PNG (cover images).
// The stored name is random, so a client-supplied file name can never reach the file system.
func (s *FileService) Store(ctx context.Context, folder string, data []byte, imagesOnly bool) (*StoredFile, error) {
	if len(data) == 0 {
		return nil, utils.FieldValidation("file", "is required")
	}
	if int64(len(data)) > s.max {
		return nil, utils.PayloadTooLarge("That file is larger than 10 MB. Please choose a smaller file.")
	}
	mime, ext, ok := utils.DetectUpload(data)
	if !ok || (imagesOnly && !utils.IsImage(mime)) {
		msg := "Only PDF, JPG and PNG files are accepted."
		if imagesOnly {
			msg = "Only JPG and PNG images are accepted."
		}
		return nil, utils.UnsupportedMedia(msg)
	}
	saved, err := s.store.Save(ctx, storage.SaveInput{Folder: folder, FileName: uuid.NewString() + ext, MIME: mime, Data: data})
	if err != nil {
		return nil, utils.Internal(err)
	}
	return &StoredFile{Key: saved.Key, MIME: mime, SHA256: utils.SHA256Hex(data), Size: int64(len(data))}, nil
}

// Open returns the stored file for download.
func (s *FileService) Open(ctx context.Context, key string) (storage.Opened, error) {
	o, err := s.store.Open(ctx, key)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return storage.Opened{}, utils.NotFound("That file does not exist.")
		}
		return storage.Opened{}, utils.Internal(err)
	}
	return o, nil
}

// MaxBytes returns the upload limit.
func (s *FileService) MaxBytes() int64 { return s.max }
