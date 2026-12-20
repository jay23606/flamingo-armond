package repository

import (
	"context"
	"time"

	"github.com/rotisserie/eris"
	"gorm.io/gorm"

	"backend/internal/domain"
)

type gormUserCardFSRS struct {
	UserID        string    `gorm:"column:user_id;primaryKey;type:uuid"`
	CardID        string    `gorm:"column:card_id;primaryKey;type:uuid"`
	State         int       `gorm:"column:state"`
	Due           time.Time `gorm:"column:due"`
	Stability     float64   `gorm:"column:stability"`
	Difficulty    float64   `gorm:"column:difficulty"`
	Reps          int       `gorm:"column:reps"`
	Lapses        int       `gorm:"column:lapses"`
	LastReview    time.Time `gorm:"column:last_review"`
	ScheduledDays int       `gorm:"column:scheduled_days"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (gormUserCardFSRS) TableName() string { return "user_card_fsrs" }

type UserCardFSRSRepository interface {
	FindByUserAndCardIDs(ctx context.Context, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error)
	FindByUserAndCardIDsTx(ctx context.Context, tx *gorm.DB, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error)
	// TallyMasteryByUser returns one row per non-empty combination of deck and tier.
	TallyMasteryByUser(ctx context.Context, userID string) ([]domain.MasteryTally, error)
	// ListStrugglingCards returns up to limit lapsed cards ordered by lapses
	// descending, stability ascending, then card ID ascending.
	// A card with no lapse is never struggling.
	ListStrugglingCards(ctx context.Context, userID string, limit int) ([]domain.StrugglingCard, error)
	// CountCardsByCardgroupForUser returns a card count for every owned deck,
	// including zero for empty decks.
	CountCardsByCardgroupForUser(ctx context.Context, userID string) (map[domain.CardgroupID]int, error)
}

type userCardFSRSRepo struct{ db *gorm.DB }

func NewUserCardFSRSRepository(db *gorm.DB) UserCardFSRSRepository {
	return &userCardFSRSRepo{db: db}
}

// TallyMasteryByUser counts the domain bounds reached by each studied card.
// Keep a sample invalid ID per group so corrupt rows cannot silently affect stats.
func (r *userCardFSRSRepo) TallyMasteryByUser(ctx context.Context, userID string) ([]domain.MasteryTally, error) {
	var rows []struct {
		domain.MasteryTally
		InvalidCardID *string
	}
	bounds := domain.MasteryTierBounds
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.cardgroup_id, width_bucket(f.stability, ARRAY[?, ?]::float8[]) AS tier,
		       COUNT(*) AS count,
		       MIN(f.card_id::text) FILTER (WHERE NOT (
		           f.state BETWEEN ? AND ? AND f.stability BETWEEN ? AND ?
		       )) AS invalid_card_id
		FROM user_card_fsrs AS f
		JOIN cards AS c ON c.id = f.card_id
		WHERE f.user_id = ?
		GROUP BY c.cardgroup_id, tier`,
		bounds[0], bounds[1], domain.FSRSPhaseNew, domain.FSRSPhaseRelearning,
		domain.MinStability, domain.MaxStability, userID).Scan(&rows).Error
	if err != nil {
		return nil, eris.Wrap(err, "repository: user card fsrs: tally mastery")
	}
	tallies := make([]domain.MasteryTally, 0, len(rows))
	for _, row := range rows {
		if row.InvalidCardID != nil {
			return nil, eris.Errorf("repository: user card fsrs: invalid phase or stability for card %s", *row.InvalidCardID)
		}
		tallies = append(tallies, row.MasteryTally)
	}
	return tallies, nil
}

// ListStrugglingCards excludes cards without lapses and ranks ties by lower
// stability, then card ID for a deterministic cutoff.
func (r *userCardFSRSRepo) ListStrugglingCards(ctx context.Context, userID string, limit int) ([]domain.StrugglingCard, error) {
	cards := make([]domain.StrugglingCard, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT card_id, lapses
		FROM user_card_fsrs
		WHERE user_id = ? AND lapses >= 1
		ORDER BY lapses DESC, stability ASC, card_id ASC
		LIMIT ?`, userID, limit).Scan(&cards).Error
	if err != nil {
		return nil, eris.Wrap(err, "repository: user card fsrs: list struggling cards")
	}
	return cards, nil
}

// CountCardsByCardgroupForUser includes every owned deck so the caller can
// infer ownership. COUNT(c.id) ignores the null card ID for an empty deck.
func (r *userCardFSRSRepo) CountCardsByCardgroupForUser(ctx context.Context, userID string) (map[domain.CardgroupID]int, error) {
	type countRow struct {
		CardgroupID domain.CardgroupID
		Total       int
	}
	var rows []countRow
	err := r.db.WithContext(ctx).
		Table("cardgroups AS cg").
		Select("cg.id AS cardgroup_id, COUNT(c.id) AS total").
		Joins("LEFT JOIN cards c ON c.cardgroup_id = cg.id").
		Where("cg.owner_id = ?", userID).
		Group("cg.id").
		Scan(&rows).Error
	if err != nil {
		return nil, eris.Wrap(err, "repository: user card fsrs: count cards by cardgroup for user")
	}
	out := make(map[domain.CardgroupID]int, len(rows))
	for _, row := range rows {
		out[row.CardgroupID] = row.Total
	}
	return out, nil
}

func (r *userCardFSRSRepo) FindByUserAndCardIDs(ctx context.Context, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error) {
	out, err := findUserCardFSRSByUserAndCardIDs(ctx, r.db, userID, cardIDs)
	if err != nil {
		return nil, eris.Wrap(err, "repository: user card fsrs: find by user and card ids")
	}
	return out, nil
}

func (r *userCardFSRSRepo) FindByUserAndCardIDsTx(ctx context.Context, tx *gorm.DB, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error) {
	out, err := findUserCardFSRSByUserAndCardIDs(ctx, tx, userID, cardIDs)
	if err != nil {
		return nil, eris.Wrap(err, "repository: user card fsrs: find by user and card ids tx")
	}
	return out, nil
}

// findUserCardFSRSByUserAndCardIDs is shared by FindByUserAndCardIDs (pool) and
// FindByUserAndCardIDsTx (transaction). It runs the (user_id, card_id IN ?)
// fetch against the supplied db handle and maps the rows into domain values. An
// empty cardIDs slice returns an empty map with no SQL (GORM drops an empty
// IN ? clause and would otherwise full-table scan). The error is returned
// unwrapped so each caller can attach its own layer prefix.
func findUserCardFSRSByUserAndCardIDs(ctx context.Context, db *gorm.DB, userID string, cardIDs []string) (map[string]*domain.UserCardFSRS, error) {
	if len(cardIDs) == 0 {
		return map[string]*domain.UserCardFSRS{}, nil
	}
	var rows []gormUserCardFSRS
	if err := db.WithContext(ctx).
		Where("user_id = ? AND card_id IN ?", userID, cardIDs).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rowsToUserCardFSRSMap(rows)
}

func rowsToUserCardFSRSMap(rows []gormUserCardFSRS) (map[string]*domain.UserCardFSRS, error) {
	out := make(map[string]*domain.UserCardFSRS, len(rows))
	for i := range rows {
		ucs, err := userCardFSRSToDomain(rows[i])
		if err != nil {
			return nil, err
		}
		out[ucs.CardID] = ucs
	}
	return out, nil
}

func userCardFSRSToRow(u *domain.UserCardFSRS) *gormUserCardFSRS {
	return &gormUserCardFSRS{
		UserID:        string(u.UserID),
		CardID:        u.CardID,
		State:         int(u.State.Phase),
		Due:           u.State.Due,
		Stability:     u.State.Stability,
		Difficulty:    u.State.Difficulty,
		Reps:          u.State.Reps,
		Lapses:        u.State.Lapses,
		LastReview:    u.State.LastReview,
		ScheduledDays: u.State.ScheduledDays,
		CreatedAt:     u.CreatedAt,
	}
}

// userCardFSRSToDomain reconstitutes a persisted row into the domain aggregate.
// Every column that the domain constrains is re-checked here rather than trusted:
// the table carries no CHECK constraints, so a row edited outside the application
// is the one way an out-of-range value can reach the domain. Rejecting is
// deliberate — non-finite or below-floor stability or difficulty on a non-New
// card would otherwise make go-fsrs reject the next swipe. FSRSScheduler.Apply
// panics far from the corrupt row, making diagnosis harder. Reps and Lapses are
// also checked because the scheduler widens them to uint64, where a negative
// persisted value becomes an enormous unsigned count; ScheduledDays is checked
// because it is never negative by construction. TallyMasteryByUser checks phase and
// stability in SQL for the stats read.
func userCardFSRSToDomain(row gormUserCardFSRS) (*domain.UserCardFSRS, error) {
	state := domain.FSRSPhase(row.State)
	if !state.IsValid() {
		return nil, eris.Errorf("repository: invalid FSRSPhase value %d for card %s", row.State, row.CardID)
	}
	if !domain.IsValidStability(row.Stability) {
		return nil, eris.Errorf("repository: invalid stability value %v for card %s", row.Stability, row.CardID)
	}
	if !domain.IsValidDifficulty(row.Difficulty) {
		return nil, eris.Errorf("repository: invalid difficulty value %v for card %s", row.Difficulty, row.CardID)
	}
	// Reps and Lapses are unvalidated by the table (no CHECK constraints) and are
	// widened to uint64 on the way into go-fsrs, where a negative value becomes an
	// enormous unsigned count that the scheduler's own Reps++ then wraps to 0 —
	// silently destroying the counter with no error. ScheduledDays is widened to
	// uint64 the same way and is never negative by construction.
	if row.Reps < 0 || row.Lapses < 0 || row.ScheduledDays < 0 {
		return nil, eris.Errorf("repository: negative counter for card %s (reps=%d lapses=%d scheduled_days=%d)",
			row.CardID, row.Reps, row.Lapses, row.ScheduledDays)
	}
	return &domain.UserCardFSRS{
		UserID: domain.UserID(row.UserID),
		CardID: row.CardID,
		State: domain.FSRSState{
			Due:           row.Due,
			Stability:     row.Stability,
			Difficulty:    row.Difficulty,
			ScheduledDays: row.ScheduledDays,
			Reps:          row.Reps,
			Lapses:        row.Lapses,
			Phase:         state,
			LastReview:    row.LastReview,
		},
		CreatedAt: row.CreatedAt,
	}, nil
}
