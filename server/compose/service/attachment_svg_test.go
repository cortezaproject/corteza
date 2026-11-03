package service

import (
	"bytes"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>`

func TestNamespaceLogoTypes(t *testing.T) {
	var (
		svc = attachment{}
		pdf = []byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n")
	)

	allowed := func(content []byte, configured ...string) bool {
		return svc.verifySizeAndMimetype(bytes.NewReader(content), int64(len(content)), 0, namespaceLogoTypes(configured)) == nil
	}

	t.Run("with nothing configured, a logo may be an SVG but not a PDF", func(t *testing.T) {
		require.True(t, allowed([]byte(testSVG)))
		require.False(t, allowed(pdf))
	})

	t.Run("a configured list replaces the default", func(t *testing.T) {
		require.False(t, allowed([]byte(testSVG), "image/png"))
		require.True(t, allowed(pdf, "application/pdf"))
	})
}

func TestProcessImage_SVGStoredAsIs(t *testing.T) {
	att := &types.Attachment{}
	att.Meta.Original.Mimetype = "image/svg+xml"
	att.Meta.Original.Extension = "svg"

	require.NoError(t, attachment{}.processImage(bytes.NewReader([]byte(testSVG)), att))
	require.Nil(t, att.Meta.Preview)
}
