package usecase

import "backend/internal/domain"

type CEFRClassifier interface {
	Classify(front string) (domain.CEFRLevel, bool)
}

type CEFRUsecase struct {
	classifier CEFRClassifier
}

func NewCEFRUsecase(classifier CEFRClassifier) *CEFRUsecase {
	if classifier == nil {
		panic("usecase: CEFRUsecase requires a non-nil classifier")
	}
	return &CEFRUsecase{classifier: classifier}
}

func (u *CEFRUsecase) Classify(front string) (domain.CEFRLevel, bool) {
	return u.classifier.Classify(front)
}
