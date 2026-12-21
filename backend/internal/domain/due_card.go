package domain

type DueCard struct {
	Card     *Card
	Schedule *UserCardFSRS
}

func (d DueCard) IsNew() bool {
	return d.Schedule == nil || d.Schedule.State.Phase == FSRSPhaseNew
}
