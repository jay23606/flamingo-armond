package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequiredTextVO_ZWJGraphemeCapPins(t *testing.T) {
	t.Parallel()

	const zwjEmoji = "\U0001F468\u200d\U0001F469\u200d\U0001F467\u200d\U0001F466"
	cases := []struct {
		name    string
		max     int
		tooLong error
		parse   func(string) error
	}{
		{"CardText", CardTextMax, ErrCardFrontTooLong, func(s string) error { _, err := ParseCardFront(s); return err }},
		{"CardgroupName", CardgroupNameMax, ErrCardgroupNameTooLong, func(s string) error { _, err := ParseCardgroupName(s); return err }},
		{"DisplayName", DisplayNameMax, ErrDisplayNameTooLong, func(s string) error { _, err := ParseDisplayName(s); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, tc.parse(strings.Repeat(zwjEmoji, tc.max)))
			require.ErrorIs(t, tc.parse(strings.Repeat(zwjEmoji, tc.max+1)), tc.tooLong)
		})
	}
}

func TestTrinaryText_Pins(t *testing.T) {
	t.Parallel()

	const zwjEmoji = "\U0001F468\u200d\U0001F469\u200d\U0001F467\u200d\U0001F466"
	blank, overCap := "   ", strings.Repeat(zwjEmoji, BioMax+1)

	bio, err := ParseBio(&blank)
	require.NoError(t, err)
	require.NotNil(t, bio.Ptr())
	require.Equal(t, "", *bio.Ptr())
	desc, err := ParseDescription(&blank)
	require.NoError(t, err)
	require.NotNil(t, desc.Ptr())
	require.Equal(t, "", *desc.Ptr())

	_, err = ParseBio(&overCap)
	require.ErrorIs(t, err, ErrBioTooLong)
	_, err = ParseDescription(&overCap)
	require.ErrorIs(t, err, ErrDescriptionTooLong)
}
