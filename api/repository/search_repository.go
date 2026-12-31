package repository

import (
	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
)

const searchColumns = `
SELECT p.id, p.initial_prompt, p.created_at,
       count(o.id) FILTER (WHERE o.status = 'active') AS active_count,
       count(o.id) AS total_count,
       max(o.last_checked_at) AS last_checked_at
FROM search_profiles AS p
LEFT JOIN rental_offers AS o ON o.search_profile_id = p.id`

func ListSearches(db library.IDB) ([]entity.DBSearch, error) {
	var rows []entity.DBSearch
	err := library.NewSession(db).Raw(searchColumns + " GROUP BY p.id ORDER BY p.id").Scan(&rows).Error
	return rows, handleDatabaseError(err)
}

// CreateSearch は検索条件を作る。required_conditions は使わないので空のオブジェクトにする
func CreateSearch(db library.IDB, prompt string) (*entity.DBSearch, error) {
	var row entity.DBSearch
	err := library.NewSession(db).Raw(
		"INSERT INTO search_profiles (initial_prompt, required_conditions) VALUES (?, '{}'::jsonb) RETURNING id, initial_prompt, created_at",
		prompt,
	).Scan(&row).Error
	return &row, handleDatabaseError(err)
}

func SearchExists(db library.IDB, id int64) (bool, error) {
	var exists bool
	err := library.NewSession(db).Raw("SELECT EXISTS (SELECT 1 FROM search_profiles WHERE id = ?)", id).Scan(&exists).Error
	return exists, handleDatabaseError(err)
}
