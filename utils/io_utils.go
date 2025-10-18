package utils

import (
	"errors"
	"io"
	"mime/multipart"
)

// ReadCloserWrapper wraps an io.ReadCloser to implement the multipart.File interface
type ReadCloserWrapper struct {
	io.ReadCloser
}

// ReadAt implements the io.ReaderAt interface required by multipart.File
// This is a simplified implementation that doesn't fully support random access
// but works for our sequential read use case
func (r *ReadCloserWrapper) ReadAt(p []byte, off int64) (n int, err error) {
	return 0, errors.New("ReadAt not supported, use Read instead")
}

// Seek implements the io.Seeker interface required by multipart.File
// This is a simplified implementation that doesn't fully support seeking
// but works for our sequential read use case
func (r *ReadCloserWrapper) Seek(offset int64, whence int) (int64, error) {
	return 0, errors.New("Seek not supported, use Read instead")
}

// Ensure ReadCloserWrapper implements multipart.File interface
var _ multipart.File = (*ReadCloserWrapper)(nil)

// NewReadCloserWrapper creates a new ReadCloserWrapper
func NewReadCloserWrapper(r io.ReadCloser) *ReadCloserWrapper {
	return &ReadCloserWrapper{r}
}
