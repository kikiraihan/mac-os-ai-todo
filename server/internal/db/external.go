package db

import (
	"database/sql"
	"errors"
)

// ExternalLink menghubungkan satu todo dengan item di layanan luar (mis. work item Meegle).
type ExternalLink struct {
	ID              int64
	UserID          int64
	TodoID          int64
	Provider        string
	ExternalID      string
	Key             string
	URL             string
	RemoteUpdatedAt string
	// InfoBlock: blok info (tautan, state, node owner) yang terakhir ditulis di awal detail todo.
	InfoBlock string
	// Parts: bagian judul terakhir dari layanan luar (JSON core.ExternalParts) untuk menyusun ulang judul.
	Parts     string
	CreatedAt string
	UpdatedAt string
}

// ExternalRef adalah tampilan ringkas link untuk klien (ikut di JSON todo).
type ExternalRef struct {
	Provider string `json:"provider"`
	Key      string `json:"key,omitempty"`
	URL      string `json:"url,omitempty"`
}

const externalCols = `id, user_id, todo_id, provider, external_id, external_key, url, remote_updated_at, info_block, parts, created_at, updated_at`

func GetExternalLink(q Q, userID int64, provider, externalID string) (ExternalLink, error) {
	var l ExternalLink
	err := q.QueryRow(`SELECT `+externalCols+` FROM external_links WHERE user_id = ? AND provider = ? AND external_id = ?`,
		userID, provider, externalID).Scan(&l.ID, &l.UserID, &l.TodoID, &l.Provider, &l.ExternalID, &l.Key, &l.URL,
		&l.RemoteUpdatedAt, &l.InfoBlock, &l.Parts, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return l, ErrNotFound
	}
	return l, err
}

func InsertExternalLink(q Q, l ExternalLink) (ExternalLink, error) {
	now := Now()
	res, err := q.Exec(`INSERT INTO external_links (user_id, todo_id, provider, external_id, external_key, url, remote_updated_at, info_block,
		parts, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, l.UserID, l.TodoID, l.Provider, l.ExternalID, l.Key, l.URL,
		l.RemoteUpdatedAt, l.InfoBlock, l.Parts, now, now)
	if err != nil {
		return l, err
	}
	l.ID, _ = res.LastInsertId()
	l.CreatedAt, l.UpdatedAt = now, now
	return l, nil
}

func UpdateExternalLink(q Q, l ExternalLink) error {
	_, err := q.Exec(`UPDATE external_links SET external_key = ?, url = ?, remote_updated_at = ?, info_block = ?, parts = ?, updated_at = ?
		WHERE id = ? AND user_id = ?`, l.Key, l.URL, l.RemoteUpdatedAt, l.InfoBlock, l.Parts, Now(), l.ID, l.UserID)
	return err
}

// ListExternalLinks: semua link pengguna untuk satu layanan.
func ListExternalLinks(q Q, userID int64, provider string) ([]ExternalLink, error) {
	rows, err := q.Query(`SELECT `+externalCols+` FROM external_links WHERE user_id = ? AND provider = ? ORDER BY id`, userID, provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExternalLink
	for rows.Next() {
		var l ExternalLink
		if err := rows.Scan(&l.ID, &l.UserID, &l.TodoID, &l.Provider, &l.ExternalID, &l.Key, &l.URL, &l.RemoteUpdatedAt, &l.InfoBlock,
			&l.Parts, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ExternalRefs mengembalikan link semua todo milik pengguna, per id todo
// (satu todo bisa punya beberapa link, mis. dari dua layanan).
func ExternalRefs(q Q, userID int64) (map[int64][]ExternalRef, error) {
	rows, err := q.Query(`SELECT todo_id, provider, external_key, url FROM external_links WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]ExternalRef{}
	for rows.Next() {
		var id int64
		var r ExternalRef
		if err := rows.Scan(&id, &r.Provider, &r.Key, &r.URL); err != nil {
			return nil, err
		}
		out[id] = append(out[id], r)
	}
	return out, rows.Err()
}
