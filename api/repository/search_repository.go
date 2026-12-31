package repository

import (
	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
)

const searchColumns = `
SELECT p.id, p.name, p.initial_prompt, p.created_at,
       count(o.id) FILTER (WHERE o.status = 'active') AS active_count,
       count(o.id) AS total_count,
       max(o.last_checked_at) AS last_checked_at
FROM search_profiles AS p
LEFT JOIN rental_offers AS o ON o.search_profile_id = p.id`

func ListSearches(db library.IDB) ([]entity.DBSearch, error) {
	var rows []entity.DBSearch
	err := library.NewSession(db).Raw(searchColumns + " WHERE p.archived_at IS NULL GROUP BY p.id ORDER BY p.id").Scan(&rows).Error
	return rows, handleDatabaseError(err)
}

// CreateSearch は検索条件を作る。required_conditions は使わないので空のオブジェクトにする
func CreateSearch(db library.IDB, name, prompt string) (*entity.DBSearch, error) {
	var row entity.DBSearch
	err := library.NewSession(db).Raw(
		"INSERT INTO search_profiles (name, initial_prompt, required_conditions) VALUES (?, ?, '{}'::jsonb) RETURNING id, name, initial_prompt, created_at",
		name, prompt,
	).Scan(&row).Error
	return &row, handleDatabaseError(err)
}

func SearchExists(db library.IDB, id int64) (bool, error) {
	var exists bool
	err := library.NewSession(db).Raw("SELECT EXISTS (SELECT 1 FROM search_profiles WHERE id = ? AND archived_at IS NULL)", id).Scan(&exists).Error
	return exists, handleDatabaseError(err)
}

// ArchiveSearch は非表示にする。対象が無いか、すでに非表示なら false
func ArchiveSearch(db library.IDB, id int64) (bool, error) {
	res := library.NewSession(db).Exec("UPDATE search_profiles SET archived_at = now() WHERE id = ? AND archived_at IS NULL", id)
	return res.RowsAffected == 1, handleDatabaseError(res.Error)
}

// GetSearch は非表示でない 1 件。無ければ nil
func GetSearch(db library.IDB, id int64) (*entity.DBSearch, error) {
	var row entity.DBSearch
	err := library.NewSession(db).Raw(searchColumns+" WHERE p.id = ? AND p.archived_at IS NULL GROUP BY p.id", id).Scan(&row).Error
	if err != nil || row.ID == 0 {
		return nil, handleDatabaseError(err)
	}
	return &row, nil
}

func RenameSearch(db library.IDB, id int64, name string) error {
	return handleDatabaseError(library.NewSession(db).Exec("UPDATE search_profiles SET name = ? WHERE id = ?", name, id).Error)
}
