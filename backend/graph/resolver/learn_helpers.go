package resolver

import (
	"context"
	"log/slog"

	"backend/graph/model"
	"backend/internal/domain"
	"backend/internal/loader"
)

// toDueCardModels maps due cards and hands their schedules to the per-request loader,
// so userCardState resolves without a second read.
func toDueCardModels(ctx context.Context, due []domain.DueCard) []*model.Card {
	loaders := loader.For(ctx)
	out := make([]*model.Card, 0, len(due))
	for _, d := range due {
		card := toCardModel(d.Card)
		if card == nil {
			slog.WarnContext(ctx, "toDueCardModels: skipping nil entry")
			continue
		}
		if loaders != nil && loaders.UserCardFSRS != nil {
			loaders.UserCardFSRS.Prime(ctx, card.ID, d.Schedule)
		}
		out = append(out, card)
	}
	return out
}
