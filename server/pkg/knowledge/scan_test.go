package knowledge

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMixedPDF builds a PDF whose pages are text, or a scanned picture where
// the text is "".
func testMixedPDF(pages ...string) []byte {
	return buildPDF(func(add func(string) int) string {
		font := add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
		img := add("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n\x80\nendstream")
		return fmt.Sprintf("<< /Font << /F1 %d 0 R >> /XObject << /Im1 %d 0 R >> >>", font, img)
	}, func(text string) string {
		if text == "" {
			return "q 612 0 0 792 0 0 cm /Im1 Do Q"
		}
		return fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
	}, pages...)
}

func TestIsPicture(t *testing.T) {
	for _, name := range []string{"board.png", "PHOTO.JPG", "a.jpeg", "x.webp", "y.gif"} {
		assert.True(t, IsPicture(name, ""), name)
	}
	assert.True(t, IsPicture("upload", "image/webp"))
	assert.False(t, IsPicture("notes.pdf", "image/png"), "the name decides first")
	assert.False(t, IsPicture("scan.tiff", ""))
	assert.False(t, IsPicture("upload", "image/svg+xml"))
}

func TestPictureJPEG(t *testing.T) {
	t.Run("a large picture is fitted, transparency on white", func(t *testing.T) {
		src := image.NewNRGBA(image.Rect(0, 0, 3000, 1500))
		var in bytes.Buffer
		require.NoError(t, png.Encode(&in, src))

		out, err := PictureJPEG(in.Bytes())
		require.NoError(t, err)
		img, err := jpeg.Decode(bytes.NewReader(out))
		require.NoError(t, err)
		assert.Equal(t, ScanSide, img.Bounds().Dx())
		assert.Equal(t, ScanSide/2, img.Bounds().Dy())
		r, g, b, _ := img.At(10, 10).RGBA()
		assert.Greater(t, r>>8, uint32(240), "transparent turns white, not black")
		assert.Greater(t, g>>8, uint32(240))
		assert.Greater(t, b>>8, uint32(240))
	})

	t.Run("a small picture keeps its size", func(t *testing.T) {
		src := image.NewRGBA(image.Rect(0, 0, 200, 100))
		src.Set(5, 5, color.Black)
		var in bytes.Buffer
		require.NoError(t, png.Encode(&in, src))
		out, err := PictureJPEG(in.Bytes())
		require.NoError(t, err)
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(out))
		require.NoError(t, err)
		assert.Equal(t, 200, cfg.Width)
	})

	t.Run("not a picture", func(t *testing.T) {
		_, err := PictureJPEG([]byte("plain text"))
		assert.Error(t, err)
	})
}

func TestPDFPageTexts(t *testing.T) {
	texts, err := PDFPageTexts(testMixedPDF("Signed contract", "", "Annex"))
	require.NoError(t, err)
	assert.Equal(t, []string{"Signed contract", "", "Annex"}, texts, "a scanned page is empty, in its place")

	texts, err = PDFPageTexts(testScanPDF(3))
	require.NoError(t, err)
	assert.Equal(t, []string{"", "", ""}, texts, "a scan has its pages, all empty")
}

func TestPDFPageJPEGs(t *testing.T) {
	pages, err := PDFPageJPEGs(testScanPDF(3), []int{0, 2})
	require.NoError(t, err)
	require.Len(t, pages, 2)
	for _, p := range pages {
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(p))
		require.NoError(t, err)
		assert.Equal(t, ScanSide, max(cfg.Width, cfg.Height), "drawn at the scan size")
	}

	_, err = PDFPageJPEGs(testScanPDF(1), []int{4})
	assert.Error(t, err, "a page past the end")
}
