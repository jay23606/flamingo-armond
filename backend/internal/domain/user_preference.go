package domain

type UserPreference struct {
	UserID                UserID
	LastViewedCardgroupID *CardgroupID
	LearnDisplayMode      LearnDisplayMode
	NewCardRatio          NewCardRatio
}

func (p *UserPreference) EffectiveNewCardRatio() NewCardRatio {
	if p == nil || p.NewCardRatio.IsZero() {
		return DefaultNewCardRatio
	}
	return p.NewCardRatio
}

func (p *UserPreference) EffectiveLearnDisplayMode() LearnDisplayMode {
	if p == nil || p.LearnDisplayMode == "" {
		return DefaultLearnDisplayMode
	}
	return p.LearnDisplayMode
}
