package objstore

import (
	"fmt"
	"github.com/pkg/errors"
	"io"
	"mime/multipart"
	"net/url"
	"time"

	"github.com/crusttech/human/server/pkg/http"
)

func FromURL(fileURL string) (io.ReadCloser, error) {
	if u, err := url.ParseRequestURI(fileURL); err != nil {
		return nil, errors.WithStack(err)
	} else if u.Scheme != "https" {
		return nil, fmt.Errorf("Only HTTPS is supported for file uploads")
	}

	client, err := http.New(&http.Config{
		Timeout: 10,
	})

	if err != nil {
		return nil, errors.WithStack(err)
	}

	req, err := client.Get(fileURL)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func FromMultipartFile(file *multipart.FileHeader) (io.ReadCloser, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return reader, nil
}

func FromAny(file *multipart.FileHeader, url string) (io.ReadCloser, error) {
	if file != nil {
		return FromMultipartFile(file)
	}
	return FromURL(url)
}

// settleTime is how long a newly written file may take to show on a slow or
// shared file system
const settleTime = time.Minute

// OpenWritten opens a file written at writtenAt. A recent file is given the
// store's time to appear; an older one that is missing is reported at once.
func OpenWritten(s Store, filename string, writtenAt time.Time) (io.ReadSeekCloser, error) {
	once, ok := s.(interface {
		OpenOnce(string) (io.ReadSeekCloser, error)
	})

	if !ok || time.Since(writtenAt) < settleTime {
		return s.Open(filename)
	}

	return once.OpenOnce(filename)
}
