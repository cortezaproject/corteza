package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseProjectAiSystemOversight(t *testing.T) {
	p, err := ParseProjectAiSystemOversight(nil)
	require.NoError(t, err)
	require.Equal(t, &ProjectAiSystemOversight{}, p)

	p, err = ParseProjectAiSystemOversight([]string{`{"who":"The duty officer","twoperson":"not applicable"}`})
	require.NoError(t, err)
	require.Equal(t, &ProjectAiSystemOversight{Who: "The duty officer", TwoPerson: "not applicable"}, p)

	_, err = ParseProjectAiSystemOversight([]string{`{"who":`})
	require.Error(t, err)
}

func TestParseProjectAiSystemTransparency(t *testing.T) {
	p, err := ParseProjectAiSystemTransparency(nil)
	require.NoError(t, err)
	require.Equal(t, &ProjectAiSystemTransparency{}, p)

	p, err = ParseProjectAiSystemTransparency([]string{`{"inputdata":"Ticket subject and body","oversightinfo":"A reviewer approves each reply"}`})
	require.NoError(t, err)
	require.Equal(t, &ProjectAiSystemTransparency{InputData: "Ticket subject and body", OversightInfo: "A reviewer approves each reply"}, p)

	_, err = ParseProjectAiSystemTransparency([]string{`[]`})
	require.Error(t, err)
}
