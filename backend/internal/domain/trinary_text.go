package domain

type trinaryText struct {
	value *string
}

func parseTrinaryText(s *string, rule textRule) (trinaryText, error) {
	if s == nil {
		return trinaryText{}, nil
	}
	trimmed, err := rule.parse(*s)
	if err != nil {
		return trinaryText{}, err
	}
	return trinaryText{value: &trimmed}, nil
}

func trinaryTextFromPtr(p *string) trinaryText {
	if p == nil {
		return trinaryText{}
	}
	s := *p
	return trinaryText{value: &s}
}

func (t trinaryText) Ptr() *string {
	if t.value == nil {
		return nil
	}
	s := *t.value
	return &s
}
