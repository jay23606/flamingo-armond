package usecase

import (
	"context"
	"errors"
	"fmt"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"
)

type AdminRoleUsecase interface {
	List(ctx context.Context) ([]*domain.Role, error)
	Get(ctx context.Context, id string) (*domain.Role, error)
	Create(ctx context.Context, name string) (CreateRoleOutcome, error)
	Update(ctx context.Context, id, name string) (UpdateRoleOutcome, error)
	Delete(ctx context.Context, id string) error
}

type CreateRoleOutcome struct {
	Role       *domain.Role
	Validation *InputValidationInfo
}

type adminRoleRepoForCRUD interface {
	FindByID(ctx context.Context, id string) (*domain.Role, error)
	Create(ctx context.Context, role *domain.Role) error
	Update(ctx context.Context, id string, name domain.RoleName) (*domain.Role, error)
	Delete(ctx context.Context, id string) error
	ListAll(ctx context.Context) ([]*domain.Role, error)
}

type adminRoleUsecase struct {
	roles     adminRoleRepoForCRUD
	adminGate *AdminGate
}

func NewAdminRole(roles adminRoleRepoForCRUD, adminGate *AdminGate) AdminRoleUsecase {
	if adminGate == nil {
		panic("usecase: admin role: adminGate is required")
	}
	return &adminRoleUsecase{roles: roles, adminGate: adminGate}
}

func (u *adminRoleUsecase) List(ctx context.Context) ([]*domain.Role, error) {
	if _, err := u.adminGate.Require(ctx, "usecase: admin role: check admin"); err != nil {
		return nil, err
	}
	roles, err := u.roles.ListAll(ctx)
	if err != nil {
		return nil, wrapInfraErr(err, "usecase: admin role list")
	}
	return roles, nil
}

func (u *adminRoleUsecase) Get(ctx context.Context, id string) (*domain.Role, error) {
	if _, err := u.adminGate.Require(ctx, "usecase: admin role: check admin"); err != nil {
		return nil, err
	}
	role, err := u.roles.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			return nil, nil
		}
		return nil, wrapInfraErr(err, "usecase: admin role get")
	}
	return role, nil
}

func (u *adminRoleUsecase) Create(ctx context.Context, name string) (CreateRoleOutcome, error) {
	if _, err := u.adminGate.Require(ctx, "usecase: admin role: check admin"); err != nil {
		return CreateRoleOutcome{}, err
	}
	parsed, err := domain.ParseRoleName(name)
	if err != nil {
		info, perr := liftValidationErr(translateRoleNameErr(err))
		if perr != nil {
			return CreateRoleOutcome{}, perr
		}
		return CreateRoleOutcome{Validation: info}, nil
	}
	role, err := domain.NewRole(parsed)
	if err != nil {
		return CreateRoleOutcome{}, wrapInfraErr(err, "usecase: admin role create: new role")
	}
	if err := u.roles.Create(ctx, role); err != nil {
		info, perr := mapAdminRoleError(err, "name", "usecase: admin role create")
		if perr != nil {
			return CreateRoleOutcome{}, perr
		}
		return CreateRoleOutcome{Validation: info}, nil
	}
	return CreateRoleOutcome{Role: role}, nil
}

type UpdateRoleOutcome struct {
	Role               *domain.Role
	Validation         *InputValidationInfo
	SystemRoleConflict *SystemRoleConflictInfo
}

type SystemRoleConflictInfo struct {
	ID   string
	Name string
}

// A concurrent delete can remove the role between lookup and update or during the subsequent fetch.
func (u *adminRoleUsecase) Update(ctx context.Context, id, name string) (UpdateRoleOutcome, error) {
	if _, err := u.adminGate.Require(ctx, "usecase: admin role: check admin"); err != nil {
		return UpdateRoleOutcome{}, err
	}
	parsed, err := domain.ParseRoleName(name)
	if err != nil {
		info, perr := liftValidationErr(translateRoleNameErr(err))
		if perr != nil {
			return UpdateRoleOutcome{}, perr
		}
		return UpdateRoleOutcome{Validation: info}, nil
	}

	existing, err := u.roles.FindByID(ctx, id)
	if err != nil {
		info, perr := mapAdminRoleError(err, "id", "usecase: admin role update: find")
		if perr != nil {
			return UpdateRoleOutcome{}, perr
		}
		return UpdateRoleOutcome{Validation: info}, nil
	}
	if err := existing.Rename(parsed); err != nil {
		if !errors.Is(err, domain.ErrSystemRoleImmutable) {
			return UpdateRoleOutcome{}, wrapInfraErr(err, "usecase: admin role update: rename")
		}
		return UpdateRoleOutcome{SystemRoleConflict: &SystemRoleConflictInfo{
			ID:   existing.ID,
			Name: string(existing.Name),
		}}, nil
	}

	role, err := u.roles.Update(ctx, id, existing.Name)
	if err != nil {
		info, perr := mapAdminRoleError(err, "id", "usecase: admin role update")
		if perr != nil {
			return UpdateRoleOutcome{}, perr
		}
		return UpdateRoleOutcome{Validation: info}, nil
	}
	return UpdateRoleOutcome{Role: role}, nil
}

// Losing admin would lock all operators out of the management API.
// Deployments may reference general by name.
// Migrations provision system roles by name, so the guard must use names too.
// Another admin can delete the role between lookup and deletion.
func (u *adminRoleUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.adminGate.Require(ctx, "usecase: admin role: check admin"); err != nil {
		return err
	}

	existing, err := u.roles.FindByID(ctx, id)
	if err != nil {
		return lowerValidationInfo(mapAdminRoleError(err, "id", "usecase: admin role delete: find"))
	}
	if err := existing.EnsureMutable(); err != nil {
		if !errors.Is(err, domain.ErrSystemRoleImmutable) {
			return wrapInfraErr(err, "usecase: admin role delete: guard")
		}
		return ucerr.NewForbiddenError(fmt.Sprintf("cannot delete system role %q", existing.Name))
	}

	if err := u.roles.Delete(ctx, id); err != nil {
		return lowerValidationInfo(mapAdminRoleError(err, "id", "usecase: admin role delete"))
	}
	return nil
}

func mapAdminRoleError(err error, notFoundField, wrap string) (*InputValidationInfo, error) {
	return classifyRepoErr(err, wrap, []SentinelMapping{
		{repository.ErrRoleNotFound, notFoundField, "role not found"},
		{repository.ErrRoleDuplicate, "name", "role name already exists"},
	})
}

func lowerValidationInfo(info *InputValidationInfo, err error) error {
	if err != nil {
		return err
	}
	if info != nil {
		return ucerr.NewValidationError(info.Field, info.Message)
	}
	return nil
}
