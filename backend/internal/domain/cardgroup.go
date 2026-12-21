package domain

import (
	"errors"
	"time"

	"github.com/rotisserie/eris"
)

const CardgroupNameMax = 100

// Bound-free sentinels use errors.New to avoid eris's message-based equality.
var (
	ErrCardgroupNameRequired         = errors.New("cardgroup: name is required")
	ErrCardgroupNameTooLong          = eris.Errorf("cardgroup: name exceeds %d characters", CardgroupNameMax)
	ErrCardgroupNameInvalidCharacter = errors.New("cardgroup: name contains a character that cannot be saved")
)

type Cardgroup struct {
	ID        CardgroupID
	OwnerID   UserID
	Name      CardgroupName
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewCardgroup(ownerID UserID, name CardgroupName, now time.Time) (*Cardgroup, error) {
	id, err := NewID()
	if err != nil {
		return nil, eris.Wrap(err, "cardgroup: new id")
	}
	return &Cardgroup{
		ID:        CardgroupID(id),
		OwnerID:   ownerID,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (c Cardgroup) IsOwnedBy(userID UserID) bool {
	return userID != "" && c.OwnerID == userID
}

// The zero-value guard protects against callers that bypass the parser. Persistence stamps the modification timestamp.
func (c *Cardgroup) Rename(name CardgroupName) error {
	if name == "" {
		return ErrCardgroupNameRequired
	}
	c.Name = name
	return nil
}
