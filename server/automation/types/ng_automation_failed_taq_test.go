package types

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/errors"
)

// TL;DR: a failed TAQ's error names the TAQ for the logs, and the name stays
// out of API responses. Example: a TAQ with no meta failed an event and the
// error still named it by its handle.
func TestWithFailedTAQ(t *testing.T) {
	t.Run("a plain error is wrapped and named", func(t *testing.T) {
		plain := fmt.Errorf("engine down")
		err := WithFailedTAQ(plain, &NgAutomation{ID: 42, Handle: "copy_rows", Meta: &NgAutomationMeta{Short: "Copy rows"}})

		taq, ok := FailedTAQOf(err)
		require.True(t, ok)
		require.Equal(t, FailedTAQ{ID: 42, Name: "Copy rows"}, taq)
		require.ErrorIs(t, err, plain)
	})

	t.Run("a TAQ without meta is named by its handle", func(t *testing.T) {
		err := WithFailedTAQ(errors.New(errors.KindAutomation, "boom"), &NgAutomation{ID: 42, Handle: "copy_rows"})

		taq, ok := FailedTAQOf(err)
		require.True(t, ok)
		require.Equal(t, "copy_rows", taq.Name)
	})

	t.Run("no error stays no error", func(t *testing.T) {
		require.NoError(t, WithFailedTAQ(nil, &NgAutomation{ID: 42}))
	})

	t.Run("the TAQ is not in the JSON", func(t *testing.T) {
		err := WithFailedTAQ(errors.New(errors.KindAutomation, "boom"), &NgAutomation{ID: 42, Meta: &NgAutomationMeta{Short: "secret name"}})

		raw, jerr := err.(*errors.Error).MarshalJSON()
		require.NoError(t, jerr)
		require.NotContains(t, string(raw), "secret name")
	})
}
