package db

import (
	"database/sql"
	"strings"
	"time"
)

// WAMessage: satu percobaan kirim pesan WhatsApp (admin → WhatsApp → Log pesan). Tanpa isi pesan;
// Recipient sudah disamarkan (62812•••890).
type WAMessage struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"userId"`
	Username  string `json:"username"`
	Kind      string `json:"kind"` // morning | evening | reminder | test | admin
	Recipient string `json:"recipient"`
	Session   string `json:"session"`
	OK        bool   `json:"ok"`
	Error     string `json:"error"`
	Chars     int    `json:"chars"`
	LatencyMs int    `json:"latencyMs"`
	CreatedAt string `json:"createdAt"`
}

func (d *DB) InsertWAMessage(m WAMessage) error {
	var uid any
	if m.UserID > 0 {
		uid = m.UserID
	}
	if m.CreatedAt == "" {
		m.CreatedAt = Stamp(time.Now())
	}
	_, err := d.Exec(`INSERT INTO wa_messages (user_id, kind, recipient, session, ok, error, chars, latency_ms, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, uid, m.Kind, m.Recipient, m.Session, boolInt(m.OK), m.Error, m.Chars, m.LatencyMs, m.CreatedAt)
	return err
}

// WAMessageFilter: filter log pesan WhatsApp.
type WAMessageFilter struct {
	Text   string // cari di username, nomor (tersamar), session, error
	Kind   string
	Status string // ok | error | ""
	Page   int
	Size   int
}

func (f WAMessageFilter) where() (string, []any) {
	var conds []string
	var args []any
	if t := strings.TrimSpace(f.Text); t != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(t) + "%"
		conds = append(conds, `(u.username LIKE ? ESCAPE '\' OR m.recipient LIKE ? ESCAPE '\' OR m.session LIKE ? ESCAPE '\' OR m.error LIKE ? ESCAPE '\')`)
		args = append(args, like, like, like, like)
	}
	if f.Kind != "" {
		conds, args = append(conds, `m.kind = ?`), append(args, f.Kind)
	}
	switch f.Status {
	case "ok":
		conds = append(conds, `m.ok = 1`)
	case "error":
		conds = append(conds, `m.ok = 0`)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// ListWAMessages: terbaru dulu, beserta jumlah total yang cocok.
func (d *DB) ListWAMessages(f WAMessageFilter) ([]WAMessage, int, error) {
	if f.Size <= 0 {
		f.Size = 50
	}
	f.Size = min(f.Size, 200)
	f.Page = max(f.Page, 1)
	where, args := f.where()
	from := ` FROM wa_messages m LEFT JOIN users u ON u.id = m.user_id`
	var total int
	if err := d.QueryRow(`SELECT COUNT(*)`+from+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := d.Query(`SELECT m.id, COALESCE(m.user_id, 0), COALESCE(u.username, ''), m.kind, m.recipient, m.session, m.ok, m.error,
		m.chars, m.latency_ms, m.created_at`+from+where+` ORDER BY m.created_at DESC, m.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Size, (f.Page-1)*f.Size)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []WAMessage{}
	for rows.Next() {
		var m WAMessage
		var ok int
		if err := rows.Scan(&m.ID, &m.UserID, &m.Username, &m.Kind, &m.Recipient, &m.Session, &ok, &m.Error, &m.Chars,
			&m.LatencyMs, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		m.OK = ok == 1
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// WAMessageStats: jumlah terkirim & gagal sejak waktu tertentu.
func (d *DB) WAMessageStats(since time.Time) (sent, failed int, err error) {
	err = d.QueryRow(`SELECT COALESCE(SUM(ok), 0), COALESCE(SUM(1 - ok), 0) FROM wa_messages WHERE created_at >= ?`, Stamp(since)).
		Scan(&sent, &failed)
	return
}

// DeleteWAMessages: ids kosong = kosongkan log.
func (d *DB) DeleteWAMessages(ids []int64) (int64, error) {
	var res sql.Result
	var err error
	if len(ids) == 0 {
		res, err = d.Exec(`DELETE FROM wa_messages`)
	} else {
		ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
		args := make([]any, len(ids))
		for i, id := range ids {
			args[i] = id
		}
		res, err = d.Exec(`DELETE FROM wa_messages WHERE id IN (`+ph+`)`, args...)
	}
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (d *DB) PruneWAMessages(before time.Time) error {
	_, err := d.Exec(`DELETE FROM wa_messages WHERE created_at < ?`, Stamp(before))
	return err
}
