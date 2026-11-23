package service

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func TestIsTIFF(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		want bool
	}{
		"little endian": {"II*\x00rest", true},
		"big endian":    {"MM\x00*rest", true},
		"png":           {"\x89PNG\r\n\x1a\n", false},
		"short":         {"II", false},
		"empty":         {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			r := bytes.NewReader([]byte(tc.data))
			require.Equal(t, tc.want, IsTIFF(r))
			rest, _ := io.ReadAll(r)
			require.Equal(t, tc.data, string(rest), "the reader is left at its start")
		})
	}
}

func TestAttachmentTIFFIsNotDecoded(t *testing.T) {
	// not a decodable image: a decode attempt would fail the call
	tiff := bytes.NewReader([]byte("II*\x00\x08\x00\x00\x00garbage"))

	att := &types.Attachment{Meta: types.AttachmentMeta{}}
	att.Meta.Original.Mimetype = "image/png"
	att.Meta.Original.Extension = "png"
	require.NoError(t, attachment{}.processImage(tiff, att))
	require.Nil(t, att.Meta.Preview)
	require.Empty(t, att.PreviewUrl)

	avatar := &types.Attachment{Kind: types.AttachmentKindAvatar}
	files, err := plain.NewWithAfero(afero.NewMemMapFs(), "test")
	require.NoError(t, err)
	err = attachment{files: files}.create(context.Background(), "me.png", int64(tiff.Len()), tiff, avatar)
	require.ErrorContains(t, err, "TIFF")
}
