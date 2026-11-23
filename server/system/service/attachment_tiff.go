package service

import (
	"bytes"
	"io"
)

// IsTIFF reports whether a file starts as a TIFF image does, whatever its
// name or declared type, and leaves the reader at its start. A TIFF is stored
// as a file and never decoded: no preview is made of one and none is taken as
// an avatar.
func IsTIFF(r io.ReadSeeker) bool {
	var head [4]byte
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return false
	}
	n, _ := io.ReadFull(r, head[:])
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return false
	}
	return n == 4 && (bytes.Equal(head[:], []byte("II*\x00")) || bytes.Equal(head[:], []byte("MM\x00*")))
}
