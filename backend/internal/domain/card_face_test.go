package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestCardFaceFromValidated_RejectsZeroValues(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		front, back CardText
		wantErr     error
	}{
		{name: "zero front", back: "back", wantErr: ErrCardFrontRequired},
		{name: "zero back", front: "front", wantErr: ErrCardBackRequired},
		{name: "both zero", wantErr: ErrCardFrontRequired},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			face, err := CardFaceFromValidated(tc.front, tc.back)
			require.ErrorIs(t, err, tc.wantErr)
			require.Zero(t, face)
		})
	}

	t.Run("keeps validated values verbatim", func(t *testing.T) {
		t.Parallel()

		want := CardFace{Front: "  front  ", Back: "  back  "}
		face, err := CardFaceFromValidated(want.Front, want.Back)
		require.NoError(t, err)
		require.Equal(t, want, face)
	})
}

func TestNewCardFace_Property_MatchesSideParsers(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		front := genText(8, CardTextMax).Draw(t, "front")
		back := genText(8, CardTextMax).Draw(t, "back")
		wantFront, wantBack, wantErr := cardSideOracle(front, back)

		face, err := NewCardFace(front, back)
		require.ErrorIs(t, err, wantErr)
		require.Equal(t, CardFace{Front: wantFront, Back: wantBack}, face)
	})
}
