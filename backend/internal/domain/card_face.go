package domain

import (
	"errors"

	"github.com/rotisserie/eris"
)

const CardTextMax = 500

// Bound-free sentinels use errors.New to avoid eris's message-based equality.
var (
	ErrCardFrontRequired         = errors.New("card: front is required")
	ErrCardFrontTooLong          = eris.Errorf("card: front exceeds %d characters", CardTextMax)
	ErrCardFrontInvalidCharacter = errors.New("card: front contains a character that cannot be saved")
	ErrCardBackRequired          = errors.New("card: back is required")
	ErrCardBackTooLong           = eris.Errorf("card: back exceeds %d characters", CardTextMax)
	ErrCardBackInvalidCharacter  = errors.New("card: back contains a character that cannot be saved")
)

type CardFace struct {
	Front CardText
	Back  CardText
}

func NewCardFace(front, back string) (CardFace, error) {
	frontText, err := ParseCardFront(front)
	if err != nil {
		return CardFace{}, err
	}
	backText, err := ParseCardBack(back)
	if err != nil {
		return CardFace{}, err
	}
	return CardFace{Front: frontText, Back: backText}, nil
}

func CardFaceFromValidated(front, back CardText) (CardFace, error) {
	if front == "" {
		return CardFace{}, ErrCardFrontRequired
	}
	if back == "" {
		return CardFace{}, ErrCardBackRequired
	}
	return CardFace{Front: front, Back: back}, nil
}

// The zero-value guard supplements side-parser validation. Persistence stamps the modification timestamp.
func (f *CardFace) UpdateFront(front CardText) error {
	if front == "" {
		return ErrCardFrontRequired
	}
	f.Front = front
	return nil
}

func (f *CardFace) UpdateBack(back CardText) error {
	if back == "" {
		return ErrCardBackRequired
	}
	f.Back = back
	return nil
}
