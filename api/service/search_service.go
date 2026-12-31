package service

import (
	"context"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/repository"
)

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func toSearch(row entity.DBSearch) entity.Search {
	s := entity.Search{
		ID: row.ID, Prompt: row.InitialPrompt, CreatedAt: formatTime(row.CreatedAt),
		ActiveCount: row.ActiveCount, TotalCount: row.TotalCount,
	}
	if row.LastCheckedAt != nil {
		v := formatTime(*row.LastCheckedAt)
		s.LastCheckedAt = &v
	}
	return s
}

func ListSearches(ctx context.Context) ([]entity.Search, error) {
	rows, err := repository.ListSearches(library.GetDB(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]entity.Search, len(rows))
	for i, row := range rows {
		out[i] = toSearch(row)
	}
	return out, nil
}

func CreateSearch(ctx context.Context, prompt string) (*entity.Search, error) {
	prompt, err := entity.NormalizePrompt(prompt)
	if err != nil {
		return nil, err
	}
	row, err := repository.CreateSearch(library.GetDB(ctx), prompt)
	if err != nil {
		return nil, err
	}
	s := toSearch(*row)
	return &s, nil
}
