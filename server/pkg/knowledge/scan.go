package knowledge

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/klippa-app/go-pdfium/requests"
	_ "golang.org/x/image/webp"
)

// ScanSide is the longest side, in pixels, a page or picture is shown to a
// model at: larger is scaled down by the providers anyway.
const ScanSide = 1568

// scanQuality is the JPEG quality pages and pictures are sent at.
const scanQuality = 85

// IsPicture says whether a file is a picture a model can be shown: PNG, JPEG,
// WebP or GIF, by its name, falling back to its MIME type.
func IsPicture(name, mime string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return true
	case "":
		switch strings.ToLower(strings.TrimSpace(strings.SplitN(mime, ";", 2)[0])) {
		case "image/png", "image/jpeg", "image/webp", "image/gif":
			return true
		}
	}
	return false
}

// PictureJPEG is a picture as a JPEG no larger than ScanSide on its longest
// side, transparency on white. A GIF gives its first frame.
func PictureJPEG(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("knowledge: reading picture: %w", err)
	}
	return scanJPEG(img)
}

// PDFPageTexts is the text of each page of a PDF, "" for a page with none,
// such as a scanned one.
func PDFPageTexts(data []byte) ([]string, error) {
	doc, err := pdfDocument(data)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(doc.Sections))
	for i, s := range doc.Sections {
		out[i] = strings.TrimSpace(s.Text)
	}
	return out, nil
}

// PDFPageJPEGs draws the given pages of a PDF (counted from 0) as JPEGs no
// larger than ScanSide on their longest side.
func PDFPageJPEGs(data []byte, pages []int) ([][]byte, error) {
	inst, err := pdfiumInstance()
	if err != nil {
		return nil, fmt.Errorf("knowledge: starting the PDF reader: %w", err)
	}

	var out [][]byte
	err = withinPDFTimeout(inst, func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("knowledge: drawing PDF page: %v", r)
			}
		}()

		opened, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
		if err != nil {
			return fmt.Errorf("knowledge: drawing PDF page: %w", err)
		}
		defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: opened.Document})

		for _, p := range pages {
			r, err := inst.RenderPageInPixels(&requests.RenderPageInPixels{
				Page:   requests.Page{ByIndex: &requests.PageByIndex{Document: opened.Document, Index: p}},
				Width:  ScanSide,
				Height: ScanSide,
			})
			if err != nil {
				return fmt.Errorf("knowledge: drawing PDF page %d: %w", p+1, err)
			}
			// The pixels live in the reader's memory until Cleanup.
			jpg, err := scanJPEG(r.Result.Image)
			r.Cleanup()
			if err != nil {
				return err
			}
			out = append(out, jpg)
		}
		return nil
	})
	return out, err
}

func scanJPEG(img image.Image) ([]byte, error) {
	if b := img.Bounds(); b.Dx() > ScanSide || b.Dy() > ScanSide {
		img = imaging.Fit(img, ScanSide, ScanSide, imaging.Lanczos)
	}
	flat := image.NewRGBA(img.Bounds())
	draw.Draw(flat, flat.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), img, img.Bounds().Min, draw.Over)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, flat, &jpeg.Options{Quality: scanQuality}); err != nil {
		return nil, fmt.Errorf("knowledge: encoding page: %w", err)
	}
	return buf.Bytes(), nil
}
