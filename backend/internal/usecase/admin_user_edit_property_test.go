package usecase

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"pgregory.net/rapid"

	"backend/internal/domain"
	"backend/internal/repository"
	"backend/internal/usecase/ucerr"
)

type adminEditRow struct {
	user  domain.User
	roles map[string]bool
}

// Rows and role sets are replaced on write, so cloning the outer map
// snapshots all persisted state. Attempted writes survive rollback.
type adminEditDB struct {
	adminUserRepository // ListPage is outside the mutation surface.
	rows                map[string]adminEditRow
	roles               map[string]*domain.Role
	count               int64
	writes              []string
	failures            map[string]error
	tx                  repository.Tx
	locks, transactions int
}

func newAdminEditDB(otherAdmin bool, count int64) *adminEditDB {
	otherRole := "general"
	if otherAdmin {
		otherRole = "admin"
	}
	return &adminEditDB{
		rows: map[string]adminEditRow{
			"self":  {domain.User{ID: "self", Version: 7}, map[string]bool{"admin": true}},
			"other": {domain.User{ID: "other", Version: 7}, map[string]bool{otherRole: true}},
		},
		roles: map[string]*domain.Role{
			"admin":   {ID: "admin", Name: domain.AdminRoleName},
			"general": {ID: "general", Name: domain.GeneralRoleName},
		},
		count: count, failures: make(map[string]error),
	}
}

func (db *adminEditDB) usecase() AdminUserUsecase {
	gate := NewAdminGate(&adminAuthChecker{admins: map[string]bool{"self": true}})
	uc := NewAdminUser(nil, db, db, db, gate).(*adminUserUsecase)
	uc.tx = func(_ context.Context, fn func(repository.Tx) error) error {
		db.transactions++
		before := maps.Clone(db.rows)
		db.tx = &gorm.DB{}
		db.locks = 0
		err := fn(db.tx)
		db.tx = nil
		if err != nil {
			db.rows = before
		}
		return err
	}
	return uc
}

func (db *adminEditDB) AcquireAdminRoleLockTx(_ context.Context, tx repository.Tx) error {
	if tx == nil || tx != db.tx {
		panic("lock outside transaction")
	}
	db.locks++
	return db.failures[fmt.Sprintf("lock%d", db.locks)]
}

func (db *adminEditDB) HasRoleTx(_ context.Context, tx repository.Tx, id string, name domain.RoleName) (bool, error) {
	if tx == nil || tx != db.tx || db.locks == 0 {
		panic("membership read without transaction lock")
	}
	if err := db.failures["membership/"+id]; err != nil {
		return false, err
	}
	// A missing user has zero matching memberships.
	return db.rows[id].roles[string(name)], nil
}

func (db *adminEditDB) CountAdminsTx(context.Context, repository.Tx) (int64, error) {
	if err := db.failures["count"]; err != nil {
		return 0, err
	}
	return db.count, nil
}

func (db *adminEditDB) FindByIDsTx(_ context.Context, _ repository.Tx, ids []string) (map[string]*domain.Role, error) {
	if err := db.failures["lookup"]; err != nil && len(ids) > 0 {
		return nil, err
	}
	found := make(map[string]*domain.Role)
	for _, id := range ids {
		if role := db.roles[id]; role != nil {
			found[id] = role
		}
	}
	return found, nil
}

func (db *adminEditDB) UpdateTxVersioned(_ context.Context, _ repository.Tx, id string, patch repository.UserUpdate, version int64) error {
	db.writes = append(db.writes, "update")
	if err := db.failures["update"]; err != nil {
		return err
	}
	row, ok := db.rows[id]
	if !ok {
		return repository.ErrNotFound
	}
	if row.user.Version != version {
		return repository.ErrConcurrentUpdate
	}
	if patch.DisplayName != nil {
		row.user.DisplayName = dnPtr(*patch.DisplayName)
	}
	if patch.Bio != nil {
		row.user.Bio = domain.BioFromPtr(patch.Bio)
	}
	row.user.Version++
	db.rows[id] = row
	return nil
}

func (db *adminEditDB) SetUserRolesTx(_ context.Context, _ repository.Tx, id string, ids []string) error {
	db.writes = append(db.writes, "replace")
	if err := db.failures["replace"]; err != nil {
		return err
	}
	row, ok := db.rows[id]
	if !ok {
		return repository.ErrUserNotFound
	}
	row.roles = make(map[string]bool)
	for _, role := range ids {
		if db.roles[role] == nil {
			return repository.ErrRoleNotFound
		}
		row.roles[role] = true
	}
	db.rows[id] = row
	return nil
}

func (db *adminEditDB) FindByID(_ context.Context, id string) (*domain.User, error) {
	if db.tx != nil {
		panic("refetch before commit")
	}
	if err := db.failures["refetch"]; err != nil {
		return nil, err
	}
	row, ok := db.rows[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &row.user, nil
}

func (db *adminEditDB) DeleteAuthUserTx(_ context.Context, _ repository.Tx, id string) error {
	db.writes = append(db.writes, "delete")
	if err := db.failures["delete"]; err != nil {
		return err
	}
	if _, ok := db.rows[id]; !ok {
		return repository.ErrNotFound
	}
	delete(db.rows, id)
	return nil
}

type adminTarget struct {
	id    string
	admin bool
	count int64
}

func drawAdminTarget(t *rapid.T) adminTarget {
	id := rapid.SampledFrom([]string{"self", "other", "missing"}).Draw(t, "target")
	admin := id == "self" || (id == "other" && rapid.Bool().Draw(t, "admin"))
	// Draw independently so another user can exercise the last-admin guard.
	return adminTarget{id, admin, rapid.Int64Range(1, 3).Draw(t, "count")}
}

func (a adminTarget) editModel(ids []string, stale bool) (result string, noWrite bool) {
	unknown := slices.Contains(ids, "unknown")
	dropsAdmin := !slices.Contains(ids, "admin")
	switch {
	case a.id == "self" && unknown:
		return "roleIds", true
	case a.id == "self" && dropsAdmin:
		return "own", true
	case a.id == "other" && dropsAdmin && a.admin && a.count <= 1:
		return "forbidden", true
	case a.id == "missing":
		return "id", false
	case stale:
		return "concurrent", false
	case unknown:
		return "roleIds", false
	default:
		return "success", false
	}
}

func (db *adminEditDB) checkAdmins(t *rapid.T) {
	for _, row := range db.rows {
		if row.roles["admin"] {
			return
		}
	}
	t.Fatal("no admin remaining")
}

func TestAdminUser_EditUser_Property_MatchesModel(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		target := drawAdminTarget(t)
		db := newAdminEditDB(target.admin, target.count)
		before := maps.Clone(db.rows)
		input := AdminEditUserInput{ExpectedVersion: 7}
		for _, id := range []string{"admin", "general", "unknown"} {
			if rapid.Bool().Draw(t, "submit "+id) {
				input.RoleIDs = append(input.RoleIDs, id)
			}
		}
		stale := rapid.Bool().Draw(t, "stale")
		if stale {
			input.ExpectedVersion--
		}
		if rapid.Bool().Draw(t, "profile") {
			input.DisplayName = ptr("  Bob  ")
			input.Bio = ptr("")
		}
		want, noWrite := target.editModel(input.RoleIDs, stale)
		got, err := db.usecase().EditUser(adminCallerCtx("self"), target.id, input)
		db.checkAdmins(t)
		if noWrite {
			require.Empty(t, db.writes)
		} else if target.id == "missing" {
			require.Equal(t, []string{"update"}, db.writes)
		}
		if want != "success" {
			require.Equal(t, before, db.rows)
		}
		if want == "forbidden" {
			require.ErrorAs(t, err, new(*ucerr.ForbiddenError))
			require.Zero(t, got)
			return
		}
		require.NoError(t, err)
		var expected AdminEditUserOutcome
		switch want {
		case "own":
			expected.CannotRevokeOwnAdmin = true
		case "concurrent":
			expected.ConcurrentUpdate = true
		case "roleIds", "id":
			require.NotNil(t, got.Validation)
			require.Equal(t, want, got.Validation.Field)
			expected.Validation = got.Validation
		case "success":
			row := before[target.id]
			row.user.Version++
			if input.DisplayName != nil {
				row.user.DisplayName = dnPtr("Bob")
				row.user.Bio = domain.BioFromPtr(ptr(""))
			}
			row.roles = make(map[string]bool)
			for _, role := range input.RoleIDs {
				row.roles[role] = true
			}
			before[target.id] = row
			require.Equal(t, before, db.rows)
			require.Equal(t, []string{"update", "replace"}, db.writes)
			expected.User = &row.user
		}
		require.Equal(t, expected, got)
	})
}

func TestAdminUser_DeleteUser_Property_MatchesModel(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		target := drawAdminTarget(t)
		db := newAdminEditDB(target.admin, target.count)
		want := maps.Clone(db.rows)
		err := db.usecase().DeleteUser(adminCallerCtx("self"), target.id)
		db.checkAdmins(t)
		switch {
		case target.id == "self", target.admin && target.count <= 1:
			require.ErrorAs(t, err, new(*ucerr.ForbiddenError))
			require.Empty(t, db.writes)
		case target.id == "missing":
			require.Equal(t, []string{"delete"}, db.writes)
			var validation *ucerr.ValidationError
			require.ErrorAs(t, err, &validation)
			require.Equal(t, "id", validation.Field)
		default:
			require.NoError(t, err)
			delete(want, target.id)
			require.Equal(t, []string{"delete"}, db.writes)
		}
		require.Equal(t, want, db.rows)
	})
}

func TestAdminUser_EditUser_InputValidation(t *testing.T) {
	t.Parallel()
	ids := make([]string, maxAdminEditRoleIDs+1)
	for i := range ids {
		ids[i] = fmt.Sprintf("role-%d", i)
	}
	for _, tc := range []struct {
		name  string
		input AdminEditUserInput
		field string
	}{
		{"long name", AdminEditUserInput{DisplayName: ptr(strings.Repeat("a", domain.DisplayNameMax+1))}, "displayName"},
		{"long bio", AdminEditUserInput{Bio: ptr(strings.Repeat("b", domain.BioMax+1))}, "bio"},
		{"duplicate", AdminEditUserInput{RoleIDs: []string{"general", "general"}}, "roleIds"},
		{"over cap", AdminEditUserInput{RoleIDs: ids}, "roleIds"},
		{"empty ID", AdminEditUserInput{RoleIDs: []string{""}}, "roleIds"},
		{"at cap", AdminEditUserInput{RoleIDs: ids[:maxAdminEditRoleIDs], ExpectedVersion: 7, DisplayName: ptr(strings.Repeat("a", domain.DisplayNameMax)), Bio: ptr(strings.Repeat("b", domain.BioMax))}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := newAdminEditDB(false, 2)
			for _, id := range ids {
				db.roles[id] = &domain.Role{ID: id, Name: domain.GeneralRoleName}
			}
			got, err := db.usecase().EditUser(adminCallerCtx("self"), "other", tc.input)
			require.NoError(t, err)
			assertAdminEditUserOutcomeXOR(t, got)
			if tc.field == "" {
				require.NotNil(t, got.User)
				require.Len(t, db.rows["other"].roles, maxAdminEditRoleIDs)
				return
			}
			require.NotNil(t, got.Validation)
			require.Equal(t, tc.field, got.Validation.Field)
			require.Zero(t, db.transactions)
			require.Empty(t, db.writes)
		})
	}
}

type adminFailureStep struct{ call, stage string }

func adminGuardSteps(prefix string) []adminFailureStep {
	return []adminFailureStep{
		{"lock1", prefix + ": lock admin role"},
		{"membership/self", prefix + ": check caller admin role"},
		{"lock2", prefix + ": count admins"},
		{"membership/other", prefix + ": check admin role"},
		{"count", prefix + ": count admins"},
	}
}

func checkAdminFailures(t *testing.T, steps []adminFailureStep, run func(AdminUserUsecase) error) {
	t.Helper()
	for _, step := range steps {
		causes := []error{errors.New("database failure"), context.Canceled}
		if step.call == "refetch" {
			causes = append(causes, repository.ErrNotFound)
		}
		for _, cause := range causes {
			t.Run(step.call+"/"+cause.Error(), func(t *testing.T) {
				db := newAdminEditDB(true, 2)
				before := maps.Clone(db.rows)
				db.failures[step.call] = cause
				err := run(db.usecase())
				if cause == context.Canceled {
					require.True(t, err == context.Canceled, "got %v", err)
				} else {
					require.ErrorIs(t, err, cause)
					stage := step.stage
					if cause == repository.ErrNotFound {
						stage += ": user disappeared"
					}
					require.True(t, strings.HasSuffix(err.Error(), stage+": "+cause.Error()), "got %v, want stage %s", err, stage)
				}
				if step.call == "refetch" {
					require.Equal(t, int64(8), db.rows["other"].user.Version)
				} else {
					require.Equal(t, before, db.rows)
				}
			})
		}
	}
}

func TestAdminUser_EditUser_StepFailures(t *testing.T) {
	t.Parallel()
	const prefix = "usecase: admin user edit"
	steps := append(adminGuardSteps(prefix),
		adminFailureStep{"lookup", prefix + ": lookup roles"},
		adminFailureStep{"update", prefix + ": update profile"},
		adminFailureStep{"replace", prefix + ": replace roles"},
		adminFailureStep{"refetch", prefix + ": refetch"},
	)
	run := func(uc AdminUserUsecase) error {
		_, err := uc.EditUser(adminCallerCtx("self"), "other", AdminEditUserInput{ExpectedVersion: 7, RoleIDs: []string{"general"}})
		return err
	}
	checkAdminFailures(t, steps, run)

}

func TestAdminUser_DeleteUser_StepFailures(t *testing.T) {
	t.Parallel()
	const prefix = "usecase: admin user: delete"
	steps := append(adminGuardSteps(prefix), adminFailureStep{"delete", prefix})
	checkAdminFailures(t, steps, func(uc AdminUserUsecase) error {
		return uc.DeleteUser(adminCallerCtx("self"), "other")
	})
}
