package domain

import (
	"errors"
	"testing"

	"github.com/rotisserie/eris"
	"github.com/stretchr/testify/require"
)

// Sentinels interpolating exported bounds use eris.Errorf, which matches errors by message.
type domainSentinel struct {
	name            string
	err             error
	identityMatched bool
}

// Eris matches duplicate messages across sentinels, and positive-only aggregate tests cannot detect those false matches.
var domainSentinels = []domainSentinel{
	{"ErrCardFrontRequired", ErrCardFrontRequired, true},
	{"ErrCardFrontTooLong", ErrCardFrontTooLong, false},
	{"ErrCardBackRequired", ErrCardBackRequired, true},
	{"ErrCardBackTooLong", ErrCardBackTooLong, false},
	{"ErrCardgroupNameRequired", ErrCardgroupNameRequired, true},
	{"ErrCardgroupNameTooLong", ErrCardgroupNameTooLong, false},
	{"ErrDisplayNameRequired", ErrDisplayNameRequired, true},
	{"ErrDisplayNameTooLong", ErrDisplayNameTooLong, false},
	{"ErrDisplayNameReserved", ErrDisplayNameReserved, true},
	{"ErrRoleNameRequired", ErrRoleNameRequired, true},
	{"ErrRoleNameTooLong", ErrRoleNameTooLong, false},
	{"ErrRoleNameInvalid", ErrRoleNameInvalid, true},
	{"ErrBioTooLong", ErrBioTooLong, false},
	{"ErrDescriptionTooLong", ErrDescriptionTooLong, false},
	{"ErrNewCardRatioDenominatorNotPositive", ErrNewCardRatioDenominatorNotPositive, true},
	{"ErrNewCardRatioShareOutOfRange", ErrNewCardRatioShareOutOfRange, true},
	{"ErrNewCardRatioDenominatorTooLarge", ErrNewCardRatioDenominatorTooLarge, false},
	{"ErrNewCardRatioNewShareTooHigh", ErrNewCardRatioNewShareTooHigh, false},
	{"ErrNewCardRatioDenominatorNotRepresentable", ErrNewCardRatioDenominatorNotRepresentable, false},
}

func TestDomainSentinels_DoNotCrossMatch(t *testing.T) {
	t.Parallel()

	for _, subject := range domainSentinels {
		t.Run(subject.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, subject.err, subject.err, "a sentinel must match itself")
			for _, other := range domainSentinels {
				if other.name == subject.name {
					continue
				}
				require.NotErrorIs(t, subject.err, other.err,
					"%s must not match %s — a shared message string would make errors.Is attribute the fault to the wrong field",
					subject.name, other.name)
			}
		})
	}
}

// Cross-matching distinct sentinels cannot detect message-based matching when their messages are unique.
func TestDomainSentinels_MatchByIdentityNotMessage(t *testing.T) {
	t.Parallel()

	for _, subject := range domainSentinels {
		if !subject.identityMatched {
			continue
		}
		t.Run(subject.name, func(t *testing.T) {
			t.Parallel()

			twin := errors.New(subject.err.Error())
			require.NotErrorIs(t, subject.err, twin,
				"%s matches a foreign error carrying the same message, so it is matched by message rather than by identity — declare it with errors.New, not eris.New",
				subject.name)
		})
	}
}

func TestDomainSentinels_SurviveErisWrap(t *testing.T) {
	t.Parallel()

	for _, subject := range domainSentinels {
		if !subject.identityMatched {
			continue
		}
		t.Run(subject.name, func(t *testing.T) {
			t.Parallel()

			wrapped := eris.Wrap(subject.err, "usecase: card: create")
			require.ErrorIs(t, wrapped, subject.err,
				"an eris.Wrap of %s must still satisfy errors.Is", subject.name)
			for _, other := range domainSentinels {
				if other.name == subject.name {
					continue
				}
				require.NotErrorIs(t, wrapped, other.err,
					"an eris.Wrap of %s must not match %s", subject.name, other.name)
			}
		})
	}
}
