package storage

import (
	"context"
	"errors"
	"io"
)

// ErrNotFound is returned by Open and Delete when the file does not exist.
var ErrNotFound = errors.New("file not found")

// SaveInput describes a file to store. Data has already been validated (type, size) by the service.
type SaveInput struct {
	Folder   string // e.g. "ngo-documents" or "covers"
	FileName string // random, server-generated, includes the extension
	MIME     string
	Data     []byte
}

// Stored identifies a saved file. Key is what the database keeps.
type Stored struct{ Key string }

// Opened is a stored file ready to be sent to a client. Local files come back as a Reader;
// remote files (Cloudinary) come back as a RedirectURL.
type Opened struct {
	Reader      io.ReadCloser
	RedirectURL string
}

// Provider is the storage contract (ADR-4). Implementations: Local, Cloudinary.
type Provider interface {
	Save(ctx context.Context, in SaveInput) (Stored, error)
	Open(ctx context.Context, key string) (Opened, error)
	Delete(ctx context.Context, key string) error
}
