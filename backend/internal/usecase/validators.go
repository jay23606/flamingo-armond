package usecase

import (
	"errors"
	"fmt"

	"github.com/rotisserie/eris"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"
)

// Without a positive first, the repository would apply an unrequested page size or silently drop the cursor.
func validateRelayArgs(first *int, after *string) error {
	if after != nil && (first == nil || *first <= 0) {
		return ucerr.NewValidationError("after", "after requires first")
	}
	return nil
}

func invalidCharacterError(field string) error {
	return ucerr.NewValidationError(field, field+" contains a character that cannot be saved")
}

// The caller's prefix identifies the field's module in the error chain.
func translateTrinaryTextErr(err error, field string, max int, tooLong, invalidCharacter error, wrap string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, invalidCharacter) {
		return invalidCharacterError(field)
	}
	if errors.Is(err, tooLong) {
		return ucerr.NewValidationError(field, fmt.Sprintf("%s must be at most %d characters", field, max))
	}
	return eris.Wrap(err, wrap)
}

func translateBioErr(err error) error {
	return translateTrinaryTextErr(err, "bio", domain.BioMax, domain.ErrBioTooLong, domain.ErrBioInvalidCharacter, "usecase: translate bio error")
}

func translateCardErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrCardFrontRequired):
		return ucerr.NewValidationError("front", "front is required")
	case errors.Is(err, domain.ErrCardFrontInvalidCharacter):
		return invalidCharacterError("front")
	case errors.Is(err, domain.ErrCardFrontTooLong):
		return ucerr.NewValidationError("front", fmt.Sprintf("front must be at most %d characters", domain.CardTextMax))
	case errors.Is(err, domain.ErrCardBackRequired):
		return ucerr.NewValidationError("back", "back is required")
	case errors.Is(err, domain.ErrCardBackInvalidCharacter):
		return invalidCharacterError("back")
	case errors.Is(err, domain.ErrCardBackTooLong):
		return ucerr.NewValidationError("back", fmt.Sprintf("back must be at most %d characters", domain.CardTextMax))
	default:
		return eris.Wrap(err, "usecase: translate card err: unexpected domain error")
	}
}

// Even text within the grapheme limit can exceed database limits, so learners need a length message.
func translateTextLengthViolation(err error) error {
	if v, ok := errors.AsType[*repository.TextLengthViolationError](err); ok {
		return ucerr.NewValidationError(v.Field, fmt.Sprintf("%s is too long", v.Field))
	}
	return nil
}

func translateMasterCardgroupNotFound(err error) error {
	if errors.Is(err, repository.ErrMasterCardgroupNotFound) {
		return ucerr.NewValidationError("masterCardgroupId", "master cardgroup not found")
	}
	return nil
}

// The cardgroup can be deleted between the ownership check and the insert.
func translateCardCardgroupNotFound(err error) error {
	if errors.Is(err, repository.ErrCardCardgroupNotFound) {
		return ucerr.NewValidationError("cardgroupId", "cardgroup not found")
	}
	return nil
}

func translateCardgroupNameErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrCardgroupNameRequired):
		return ucerr.NewValidationError("name", "name is required")
	case errors.Is(err, domain.ErrCardgroupNameInvalidCharacter):
		return invalidCharacterError("name")
	case errors.Is(err, domain.ErrCardgroupNameTooLong):
		return ucerr.NewValidationError("name", fmt.Sprintf("name must be at most %d characters", domain.CardgroupNameMax))
	default:
		return eris.Wrap(err, "usecase: translate cardgroup name error")
	}
}

func translateDescriptionErr(err error) error {
	return translateTrinaryTextErr(err, "description", domain.DescriptionMax, domain.ErrDescriptionTooLong, domain.ErrDescriptionInvalidCharacter, "usecase: translate description error")
}

func translateDisplayNameErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrDisplayNameRequired):
		return ucerr.NewValidationError("displayName", "displayName is required")
	case errors.Is(err, domain.ErrDisplayNameInvalidCharacter):
		return invalidCharacterError("displayName")
	case errors.Is(err, domain.ErrDisplayNameTooLong):
		return ucerr.NewValidationError("displayName", fmt.Sprintf("displayName must be at most %d characters", domain.DisplayNameMax))
	case errors.Is(err, domain.ErrDisplayNameReserved):
		return ucerr.NewValidationError("displayName", "displayName is reserved")
	default:
		return eris.Wrap(err, "usecase: translate display name error")
	}
}

func translateRoleNameErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrRoleNameRequired):
		return ucerr.NewValidationError("name", "name is required")
	case errors.Is(err, domain.ErrRoleNameTooLong):
		return ucerr.NewValidationError("name", fmt.Sprintf("name must be at most %d characters", domain.RoleNameMax))
	case errors.Is(err, domain.ErrRoleNameInvalid):
		return ucerr.NewValidationError("name", "name must contain only lowercase letters, digits, '_' or '-'")
	default:
		return eris.Wrap(err, "usecase: translate role name error")
	}
}

type InputValidationInfo struct {
	Field   string
	Message string
}

// The frontend cannot associate an empty field name with an input.
func NewInputValidationInfo(field, message string) *InputValidationInfo {
	if field == "" {
		panic("usecase.NewInputValidationInfo: field must be non-empty")
	}
	return &InputValidationInfo{Field: field, Message: message}
}

func liftValidationErr(err error) (*InputValidationInfo, error) {
	if err == nil {
		return nil, nil
	}
	if ve, ok := errors.AsType[*ucerr.ValidationError](err); ok {
		return NewInputValidationInfo(ve.Field, ve.Message), nil
	}
	return nil, err
}

type SentinelMapping struct {
	Sentinel error
	Field    string
	Message  string
}

func classifyRepoErr(err error, wrap string, mappings []SentinelMapping) (*InputValidationInfo, error) {
	for _, m := range mappings {
		if errors.Is(err, m.Sentinel) {
			return NewInputValidationInfo(m.Field, m.Message), nil
		}
	}
	return nil, wrapInfraErr(err, wrap)
}
