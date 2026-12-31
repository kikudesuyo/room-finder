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
