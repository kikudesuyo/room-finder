package service

import (
	"context"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/repository"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func toSearch(row entity.DBSearch) entity.Search {
	s := entity.Search{
		ID: row.ID, Name: row.Name, Prompt: row.InitialPrompt, CreatedAt: formatTime(row.CreatedAt),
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

func CreateSearch(ctx context.Context, name, prompt string) (*entity.Search, error) {
	req := entity.SearchRequest{Name: name, Prompt: prompt}
	if err := req.ValidateAndParse(); err != nil {
		return nil, err
	}
	row, err := repository.CreateSearch(library.GetDB(ctx), req.Name, req.Prompt)
	if err != nil {
		return nil, err
	}
	s := toSearch(*row)
	return &s, nil
}

// ReplaceSearch はリストを直す。条件の文章が変わるときは新しい行を作って古い行を非表示にし、
// 名前だけのときはそのまま直す。name が空なら元の名前を残す
func ReplaceSearch(ctx context.Context, oldID int64, name, prompt string) (*entity.Search, error) {
	req := entity.SearchRequest{Name: name, Prompt: prompt}
	if err := req.ValidateAndParse(); err != nil {
		return nil, err
	}
	tx := repository.BeginTx(library.GetDB(ctx))
	defer repository.RollbackTx(tx)
	old, err := repository.GetSearch(tx, oldID)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, xerror.NotFoundErr()
	}
	if req.Name == "" {
		req.Name = old.Name
	}
	var row *entity.DBSearch
	if req.Prompt == old.InitialPrompt {
		if err := repository.RenameSearch(tx, oldID, req.Name); err != nil {
			return nil, err
		}
		old.Name, row = req.Name, old
	} else {
		ok, err := repository.ArchiveSearch(tx, oldID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, xerror.NotFoundErr()
		}
		if row, err = repository.CreateSearch(tx, req.Name, req.Prompt); err != nil {
			return nil, err
		}
	}
	if err := repository.CommitTx(tx); err != nil {
		return nil, err
	}
	s := toSearch(*row)
	return &s, nil
}
