package minio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	minio "github.com/minio/minio-go/v6"
	"github.com/minio/minio-go/v6/pkg/encrypt"
	"github.com/minio/minio-go/v6/pkg/s3utils"
)

type (
	Options struct {
		Endpoint string
		Secure   bool
		Strict   bool

		AccessKeyID     string
		SecretAccessKey string

		ServerSideEncryptKey []byte
	}

	minioClient interface {
		BucketExists(bucketName string) (bool, error)
		MakeBucket(bucketName string, location string) (err error)
		PutObject(bucketName, objectName string, reader io.Reader, objectSize int64, opts minio.PutObjectOptions) (n int64, err error)
		RemoveObject(bucketName, objectName string) error
		GetObject(bucketName, objectName string, opts minio.GetObjectOptions) (*minio.Object, error)
	}

	store struct {
		bucket     string
		pathPrefix string
		component  string

		mc  minioClient
		sse encrypt.ServerSide

		originalFn func(id uint64, ext string) string
		previewFn  func(id uint64, ext string) string
	}
)

const (
	// unknownSizePartSize is the part a save of unknown size buffers; the
	// smallest part S3 takes.
	unknownSizePartSize = 5 << 20

	// maxUnknownSizeParts is the most parts one upload takes.
	maxUnknownSizeParts = 10000
)

var (
	defPreviewFn = func(id uint64, ext string) string {
		return fmt.Sprintf("%d_preview.%s", id, ext)
	}

	defOriginalFn = func(id uint64, ext string) string {
		return fmt.Sprintf("%d.%s", id, ext)
	}
)

func New(bucket, pathPrefix, component string, opt Options) (s *store, err error) {
	client, err := minio.New(opt.Endpoint, opt.AccessKeyID, opt.SecretAccessKey, opt.Secure)
	if err != nil {
		return nil, err
	}
	return newWithClient(client, bucket, pathPrefix, component, opt)
}

func newWithClient(mc minioClient, bucket, pathPrefix, component string, opt Options) (s *store, err error) {
	s = &store{
		bucket:     bucket,
		pathPrefix: pathPrefix,
		component:  component,
		mc:         mc,

		originalFn: defOriginalFn,
		previewFn:  defPreviewFn,
	}

	if err = s3utils.CheckValidBucketName(s.bucket); err != nil {
		return nil, err
	}

	if e, err := s.mc.BucketExists(s.bucket); err != nil {
		return nil, err
	} else if !e {
		if opt.Strict {
			return nil, fmt.Errorf("bucket %q does not exist", s.bucket)
		}

		err = s.mc.MakeBucket(s.bucket, "us-east-1")
		if err != nil {
			return nil, err
		}
	}

	if len(opt.ServerSideEncryptKey) > 0 {
		s.sse, err = encrypt.NewSSEC(opt.ServerSideEncryptKey)
		if err != nil {
			return nil, err
		}
	}

	return
}

func (s *store) check(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("Invalid name when trying to store object: '%s' (for %s)", name, s.bucket)
	}

	return nil
}

func (s store) Original(id uint64, ext string) string {
	// @todo presigned URL
	return s.originalFn(id, ext)
}

func (s store) Preview(id uint64, ext string) string {
	// @todo presigned URL
	return s.previewFn(id, ext)

}

// Save stores the rest of f. A reader that cannot tell its size is uploaded
// in parts of unknownSizePartSize, at most maxUnknownSizeParts of them.
func (s store) Save(name string, f io.Reader) (err error) {
	r, size, err := sized(f)
	if err != nil {
		return err
	}

	opts := minio.PutObjectOptions{ServerSideEncryption: s.sse}
	if size < 0 {
		opts.PartSize = unknownSizePartSize
	}

	objectName := s.getObjectName(name)
	n, err := s.mc.PutObject(s.bucket, objectName, r, size, opts)
	if err != nil {
		return err
	}

	if size < 0 && n == unknownSizePartSize*maxUnknownSizeParts {
		if m, _ := io.ReadFull(r, make([]byte, 1)); m > 0 {
			_ = s.mc.RemoveObject(s.bucket, objectName)
			return fmt.Errorf("cannot store %q: a file of unknown size is limited to %d bytes", name, n)
		}
	}

	return nil
}

// sized returns the rest of f and its size, -1 when f cannot tell. A seeker
// read part-way comes back as a reader of its rest alone, since minio-go
// rewinds a seekable body to its start; a bytes buffer comes back seekable,
// so minio-go can retry it.
func sized(f io.Reader) (io.Reader, int64, error) {
	if s, ok := f.(io.Seeker); ok {
		if cur, err := s.Seek(0, io.SeekCurrent); err == nil {
			if end, err := s.Seek(0, io.SeekEnd); err == nil {
				if _, err = s.Seek(cur, io.SeekStart); err != nil {
					return nil, 0, err
				}

				size := end - cur
				switch ra, ok := f.(io.ReaderAt); {
				case cur == 0:
					return f, size, nil
				case ok:
					return io.NewSectionReader(ra, cur, size), size, nil
				default:
					return io.LimitReader(f, size), size, nil
				}
			}
		}
	}

	if b, ok := f.(*bytes.Buffer); ok {
		return bytes.NewReader(b.Bytes()), int64(b.Len()), nil
	}

	if l, ok := f.(interface{ Len() int }); ok {
		return f, int64(l.Len()), nil
	}

	return f, -1, nil
}

func (s store) Remove(name string) error {
	return s.mc.RemoveObject(s.bucket, s.getObjectName(name))
}

func (s store) Open(name string) (io.ReadSeekCloser, error) {
	return s.mc.GetObject(s.bucket, s.getObjectName(name), minio.GetObjectOptions{
		ServerSideEncryption: s.sse,
	})
}

func (s *store) Healthcheck(_ context.Context) error {
	return nil
}

// getObjectName prefix path to object name
func (s *store) getObjectName(name string) (out string) {
	path := strings.Replace(s.pathPrefix, "{component}", s.component, 1)
	return fmt.Sprintf("%s%s", path, name)
}

// GetBucket return bucket name based on storage option bucket, separator or bucketName
func GetBucket(bucket, component string) string {
	return strings.Replace(bucket, "{component}", component, 1)
}
