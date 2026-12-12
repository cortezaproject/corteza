package minio

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	minio "github.com/minio/minio-go/v6"
	"github.com/stretchr/testify/require"
)

// fakeS3 is the part of the S3 API a save uses, keeping objects in memory.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
	parts   map[string]map[int][]byte
	uploads map[string]int

	// failPuts is how many object uploads fail before one is stored.
	failPuts int
}

func newFakeS3() *fakeS3 {
	return &fakeS3{
		objects: map[string][]byte{},
		parts:   map[string]map[int][]byte{},
		uploads: map[string]int{},
	}
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	key := strings.TrimPrefix(r.URL.Path, "/")

	f.mu.Lock()
	defer f.mu.Unlock()

	switch {
	case r.Method == http.MethodGet && q.Has("location"):
		fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?><LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">us-east-1</LocationConstraint>`)

	case r.Method == http.MethodHead:

	case r.Method == http.MethodPost && q.Has("uploads"):
		f.parts[key] = map[int][]byte{}
		fmt.Fprintf(w, `<InitiateMultipartUploadResult><Bucket>b</Bucket><Key>%s</Key><UploadId>u1</UploadId></InitiateMultipartUploadResult>`, key)

	case r.Method == http.MethodPut && q.Has("uploadId"):
		n, _ := strconv.Atoi(q.Get("partNumber"))
		f.parts[key][n] = readS3Body(r)
		f.uploads[key]++
		w.Header().Set("ETag", fmt.Sprintf(`"%d"`, n))

	case r.Method == http.MethodPost && q.Has("uploadId"):
		var nn []int
		for n := range f.parts[key] {
			nn = append(nn, n)
		}
		sort.Ints(nn)
		var obj []byte
		for _, n := range nn {
			obj = append(obj, f.parts[key][n]...)
		}
		f.objects[key] = obj
		fmt.Fprintf(w, `<CompleteMultipartUploadResult><Bucket>b</Bucket><Key>%s</Key><ETag>"x"</ETag></CompleteMultipartUploadResult>`, key)

	case r.Method == http.MethodPut && f.failPuts > 0:
		f.failPuts--
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusServiceUnavailable)

	case r.Method == http.MethodPut:
		f.objects[key] = readS3Body(r)
		w.Header().Set("ETag", `"x"`)

	case r.Method == http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

// readS3Body reads a request body, decoding the aws-chunked encoding of a
// streaming-signed upload.
func readS3Body(r *http.Request) []byte {
	if r.Header.Get("X-Amz-Content-Sha256") != "STREAMING-AWS4-HMAC-SHA256-PAYLOAD" {
		b, _ := io.ReadAll(r.Body)
		return b
	}

	var (
		out []byte
		br  = bufio.NewReader(r.Body)
	)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return out
		}
		size, _ := strconv.ParseInt(strings.SplitN(strings.TrimSpace(line), ";", 2)[0], 16, 64)
		if size == 0 {
			return out
		}
		chunk := make([]byte, size)
		if _, err = io.ReadFull(br, chunk); err != nil {
			return out
		}
		out = append(out, chunk...)
		_, _ = br.Discard(2)
	}
}

func newFakeStore(t *testing.T) (*store, *fakeS3) {
	// A failed request fails the test at once instead of retrying.
	prev := minio.MaxRetry
	minio.MaxRetry = 1
	t.Cleanup(func() { minio.MaxRetry = prev })

	fake := newFakeS3()
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	s, err := New("files", "", "test", Options{
		Endpoint:        srv.Listener.Addr().String(),
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	})
	require.NoError(t, err)
	return s, fake
}

// allocated is how many bytes the heap handed out while fn ran.
func allocated(fn func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	fn()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// noSize is a reader that cannot tell its size.
type noSize struct{ io.Reader }

func TestSaveAllocatesForTheFileNotAPart(t *testing.T) {
	const (
		content = "small file"

		// A save of a known size streams the file.
		knownLimit = 2 << 20
		// A save of an unknown size buffers one small part.
		unknownLimit = unknownSizePartSize + 2<<20
	)

	osFile := func(t *testing.T) io.Reader {
		p := filepath.Join(t.TempDir(), "upload")
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
		f, err := os.Open(p)
		require.NoError(t, err)
		t.Cleanup(func() { _ = f.Close() })
		return f
	}

	cases := []struct {
		name   string
		reader func(t *testing.T) io.Reader
		limit  uint64
	}{
		{"uploaded file on disk", osFile, knownLimit},
		{"uploaded file in memory", func(*testing.T) io.Reader {
			return io.NewSectionReader(strings.NewReader(content), 0, int64(len(content)))
		}, knownLimit},
		{"bytes buffer", func(*testing.T) io.Reader { return bytes.NewBufferString(content) }, knownLimit},
		{"reader with no size", func(*testing.T) io.Reader { return noSize{strings.NewReader(content)} }, unknownLimit},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, fake := newFakeStore(t)
			r := c.reader(t)

			var err error
			n := allocated(func() { err = s.Save("1.txt", r) })

			t.Logf("saving a %d-byte file allocated %d KiB", len(content), n>>10)
			require.NoError(t, err)
			require.Equal(t, content, string(fake.objects["files/1.txt"]))
			require.Less(t, n, c.limit, "saving a %d-byte file allocated %d MiB", len(content), n>>20)
		})
	}
}

func TestSaveFromAReaderReadPartWayStoresTheRest(t *testing.T) {
	cases := []struct {
		name string
		wrap func(r *strings.Reader) io.Reader
	}{
		{"seeker that reads at", func(r *strings.Reader) io.Reader { return r }},
		{"seeker alone", func(r *strings.Reader) io.Reader { return seekerOnly{r} }},
		{"reader with no size", func(r *strings.Reader) io.Reader { return noSize{r} }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, fake := newFakeStore(t)

			r := strings.NewReader("skipped|stored")
			_, err := r.Seek(int64(len("skipped|")), io.SeekStart)
			require.NoError(t, err)

			require.NoError(t, s.Save("1.txt", c.wrap(r)))
			require.Equal(t, "stored", string(fake.objects["files/1.txt"]))
		})
	}
}

// seekerOnly hides all but a reader's Read and Seek.
type seekerOnly struct{ rs io.ReadSeeker }

func (r seekerOnly) Read(p []byte) (int, error)                { return r.rs.Read(p) }
func (r seekerOnly) Seek(off int64, whence int) (int64, error) { return r.rs.Seek(off, whence) }

func TestSaveOfAKnownSizeIsRetried(t *testing.T) {
	cases := []struct {
		name   string
		reader func() io.Reader
	}{
		{"uploaded file in memory", func() io.Reader { return strings.NewReader("small file") }},
		{"bytes buffer", func() io.Reader { return bytes.NewBufferString("small file") }},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, fake := newFakeStore(t)
			minio.MaxRetry = 2
			fake.failPuts = 1

			require.NoError(t, s.Save("1.txt", c.reader()))
			require.Equal(t, "small file", string(fake.objects["files/1.txt"]))
		})
	}
}

func TestSaveOfUnknownSizeLargerThanOnePart(t *testing.T) {
	s, fake := newFakeStore(t)

	content := make([]byte, unknownSizePartSize+1000)
	for i := range content {
		content[i] = byte(i % 251)
	}

	require.NoError(t, s.Save("big.bin", noSize{bytes.NewReader(content)}))
	require.Equal(t, 2, fake.uploads["files/big.bin"])
	require.True(t, bytes.Equal(content, fake.objects["files/big.bin"]), "stored bytes differ from the file")
}

// cappedClient reports an upload of n bytes without reading any, the way
// minio-go stops after its last part of a save of unknown size.
type cappedClient struct {
	testMinio
	n       int64
	removed []string
}

func (c *cappedClient) PutObject(_, _ string, _ io.Reader, _ int64, _ minio.PutObjectOptions) (int64, error) {
	return c.n, nil
}

func (c *cappedClient) RemoveObject(_, name string) error {
	c.removed = append(c.removed, name)
	return nil
}

func TestSaveOfUnknownSizeOverTheLimitFails(t *testing.T) {
	const max = unknownSizePartSize * maxUnknownSizeParts

	t.Run("over", func(t *testing.T) {
		mc := &cappedClient{n: max}
		s := &store{mc: mc}

		require.Error(t, s.Save("big.bin", noSize{strings.NewReader("left over")}))
		require.Equal(t, []string{"big.bin"}, mc.removed)
	})

	t.Run("exactly at", func(t *testing.T) {
		mc := &cappedClient{n: max}
		s := &store{mc: mc}

		require.NoError(t, s.Save("big.bin", noSize{strings.NewReader("")}))
		require.Empty(t, mc.removed)
	})
}
