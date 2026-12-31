package entity

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/kikudesuyo/room-finder/api/xerror"
)

// MaxPromptRunes は検索条件の文章の上限
const MaxPromptRunes = 4000

// Search は検索条件。時刻は RFC3339
type Search struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Prompt        string  `json:"prompt"`
	CreatedAt     string  `json:"created_at"`
	ActiveCount   int     `json:"active_count"`
	TotalCount    int     `json:"total_count"`
	LastCheckedAt *string `json:"last_checked_at"`
}

// NormalizePrompt は検索条件の文章を検証して前後の空白を落とす
func NormalizePrompt(prompt string) (string, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > MaxPromptRunes || strings.ContainsRune(prompt, 0) {
		return "", xerror.InvalidInputErr(errors.New("prompt length"))
	}
	return prompt, nil
}

// MaxNameRunes はリストの名前の上限
const MaxNameRunes = 40

// NormalizeName はリストの名前を検証して前後の空白を落とす。空でもよい
func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > MaxNameRunes || strings.ContainsRune(name, 0) {
		return "", xerror.InvalidInputErr(errors.New("name length"))
	}
	return name, nil
}

// SearchRequest は POST /api/searches と POST /api/searches/{id}/replace
type SearchRequest struct {
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
}

func (r *SearchRequest) ValidateAndParse() error {
	name, err := NormalizeName(r.Name)
	if err != nil {
		return err
	}
	prompt, err := NormalizePrompt(r.Prompt)
	r.Name, r.Prompt = name, prompt
	return err
}
