package domain

import (
	"time"

	"github.com/rotisserie/eris"
)

type MasterCard struct {
	ID                string
	MasterCardgroupID string
	CardFace
	Position  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (m *MasterCard) BelongsToMasterCardgroup(masterCardgroupID string) bool {
	return masterCardgroupID != "" && m.MasterCardgroupID == masterCardgroupID
}

func NewMasterCard(masterCardgroupID, front, back string, position int, now time.Time) (*MasterCard, error) {
	face, err := NewCardFace(front, back)
	if err != nil {
		return nil, err
	}
	return newMasterCard(masterCardgroupID, face, position, now)
}

func NewMasterCardFromValidated(masterCardgroupID string, front, back CardText, position int, now time.Time) (*MasterCard, error) {
	face, err := CardFaceFromValidated(front, back)
	if err != nil {
		return nil, err
	}
	return newMasterCard(masterCardgroupID, face, position, now)
}

func newMasterCard(masterCardgroupID string, face CardFace, position int, now time.Time) (*MasterCard, error) {
	id, err := NewID()
	if err != nil {
		return nil, eris.Wrap(err, "master card: new id")
	}
	return &MasterCard{
		ID:                id,
		MasterCardgroupID: masterCardgroupID,
		CardFace:          face,
		Position:          position,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}
