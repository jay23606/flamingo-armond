package domain

// DueCard is a Card paired with the viewer's schedule for queueing decisions.
// Schedule is nil exactly when the viewer has never reviewed the card.
type DueCard struct {
	Card     *Card
	Schedule *UserCardFSRS
}

// IsNew reports whether the ordering policy treats the card as new.
func (d DueCard) IsNew() bool {
	return d.Schedule == nil || d.Schedule.State.Phase == FSRSPhaseNew
}
