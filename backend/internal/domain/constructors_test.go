package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestConstructors_IDFailure(t *testing.T) {
	// The package-level newV7 seam requires sequential execution.
	orig := newV7
	idErr := errors.New("crypto/rand unavailable")
	newV7 = func() (uuid.UUID, error) { return uuid.UUID{}, idErr }
	t.Cleanup(func() { newV7 = orig })

	now := time.Date(2026, 4, 26, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		prefix string
		build  func() (any, error)
	}{
		{"NewCard", "card: new id", func() (any, error) {
			return NewCard("cg", "front", "back", 0, now)
		}},
		{"NewCardFromValidated", "card: new id", func() (any, error) {
			return NewCardFromValidated("cg", "front", "back", 0, now)
		}},
		{"NewMasterCard", "master card: new id", func() (any, error) {
			return NewMasterCard("mcg", "front", "back", 0, now)
		}},
		{"NewMasterCardFromValidated", "master card: new id", func() (any, error) {
			return NewMasterCardFromValidated("mcg", "front", "back", 0, now)
		}},
		{"NewMasterCardgroup", "master cardgroup: new id", func() (any, error) {
			return NewMasterCardgroup("Starter", Description{}, false, 0, now)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.build()
			require.Nil(t, got)
			require.ErrorIs(t, err, idErr)
			require.ErrorContains(t, err, "domain: new uuid v7")
			require.True(t, strings.HasPrefix(err.Error(), tc.prefix+":"))
		})
	}
}

func TestDomainTypes_HaveNoStructTags(t *testing.T) {
	t.Parallel()

	types := []reflect.Type{
		reflect.TypeFor[Card](),
		reflect.TypeFor[Cardgroup](),
		reflect.TypeFor[Role](),
		reflect.TypeFor[User](),
		reflect.TypeFor[MasterCard](),
		reflect.TypeFor[MasterCardgroup](),
		reflect.TypeFor[UserCardFSRS](),
		reflect.TypeFor[SwipeRecord](),
	}
	for _, typ := range types {
		t.Run(typ.Name(), func(t *testing.T) {
			for _, field := range reflect.VisibleFields(typ) {
				require.Empty(t, field.Tag, "%s.%s has struct tags", typ.Name(), field.Name)
			}
		})
	}
}
