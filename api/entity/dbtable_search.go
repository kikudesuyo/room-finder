package entity

import "time"

// DBSearch は search_profiles の行に募集の集計を足したもの
type DBSearch struct {
	ID            int64
	Name          string
	InitialPrompt string
	CreatedAt     time.Time
	ActiveCount   int
	TotalCount    int
	LastCheckedAt *time.Time
}
