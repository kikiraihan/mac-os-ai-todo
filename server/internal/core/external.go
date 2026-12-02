package core

import (
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"aitodo/server/internal/db"
)

// Impor satu arah item dari layanan luar (saat ini hanya Meegle) menjadi todo.
// Datanya dibaca AI/agen pengguna sendiri (mis. lewat meegle-cli) lalu dikirim
// lewat MCP; server tidak pernah memegang token layanan luar itu.
//
// Pemilik field (supaya tidak saling timpa):
//   - Judul & tenggat milik layanan luar: diperbarui saat item di sana berubah.
//   - Detail, kategori, prioritas: hanya diisi saat todo dibuat, sesudahnya milik pengguna.
//   - Selesai di sana → todo diselesaikan; dibuka lagi di sana tidak membuka todo
//     (selesai di AI Todo tetap selesai).
//   - Todo yang dihapus pengguna tidak diimpor ulang.

const (
	ProviderMeegle = "meegle"

	MaxExternalID  = 100
	MaxExternalKey = 40
	MaxExternalURL = 500
)

var ExternalProviders = map[string]string{ProviderMeegle: "Meegle"}

// ExternalItem adalah satu item dari layanan luar.
type ExternalItem struct {
	ExternalID string `json:"external_id"`
	Key        string `json:"key"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	Notes      string `json:"notes"`
	// DueDate: nil = tidak dikirim (tenggat todo tidak disentuh), "" = hapus tenggat.
	DueDate  *string `json:"due_date"`
	Priority string  `json:"priority"`
	List     string  `json:"list"`
	Done     bool    `json:"done"`
	// UpdatedAt: stempel perubahan terakhir di layanan luar (bebas formatnya).
	// Sama dengan impor sebelumnya = item tidak berubah → todo tidak disentuh.
	UpdatedAt string `json:"updated_at"`
}

// Hasil impor per item.
const (
	ExtCreated   = "created"
	ExtUpdated   = "updated"
	ExtCompleted = "completed"
	ExtUnchanged = "unchanged"
	ExtSkipped   = "skipped"
)

type ExternalResult struct {
	ExternalID string `json:"external_id"`
	Action     string `json:"action"`
	TodoID     int64  `json:"todo_id,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

func validateExternal(provider string, it *ExternalItem) error {
	if _, ok := ExternalProviders[provider]; !ok {
		return invalid("layanan %q tidak dikenal", provider)
	}
	it.ExternalID = clean(it.ExternalID)
	it.Key = strings.ReplaceAll(clean(it.Key), "\n", " ")
	it.URL = clean(it.URL)
	it.UpdatedAt = clean(it.UpdatedAt)
	if it.ExternalID == "" {
		return invalid("external_id wajib diisi")
	}
	if utf8.RuneCountInString(it.ExternalID) > MaxExternalID {
		return invalid("external_id maksimal %d karakter", MaxExternalID)
	}
	if utf8.RuneCountInString(it.Key) > MaxExternalKey {
		return invalid("key maksimal %d karakter", MaxExternalKey)
	}
	if utf8.RuneCountInString(it.UpdatedAt) > 64 {
		return invalid("updated_at terlalu panjang")
	}
	if it.URL != "" {
		// Hanya https: tautan ini ditampilkan sebagai link di klien.
		u, err := url.Parse(it.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" || len(it.URL) > MaxExternalURL {
			return invalid("url harus alamat https yang valid (maks. %d karakter)", MaxExternalURL)
		}
	}
	return nil
}

// UpsertExternalTodo membuat atau memperbarui todo untuk satu item luar.
// Semua perubahan lewat CreateTodo/UpdateTodo/CompleteTodo (validasi sama).
func UpsertExternalTodo(c *Ctx, provider string, it ExternalItem) (ExternalResult, error) {
	if err := validateExternal(provider, &it); err != nil {
		return ExternalResult{}, err
	}
	res := ExternalResult{ExternalID: it.ExternalID}
	link, err := db.GetExternalLink(c.Q, c.UserID, provider, it.ExternalID)
	switch {
	case errors.Is(err, db.ErrNotFound):
		if it.Done {
			res.Action, res.Reason = ExtSkipped, "sudah selesai di "+ExternalProviders[provider]
			return res, nil
		}
		list := it.List
		if strings.TrimSpace(list) == "" {
			list = ExternalProviders[provider]
		}
		cc := *c
		cc.Source = provider
		t, err := CreateTodo(&cc, TodoInput{Title: &it.Title, Notes: &it.Notes, List: &list, Priority: optional(it.Priority),
			DueDate: it.DueDate})
		if err != nil {
			return res, err
		}
		if _, err := db.InsertExternalLink(c.Q, db.ExternalLink{UserID: c.UserID, TodoID: t.ID, Provider: provider,
			ExternalID: it.ExternalID, Key: it.Key, URL: it.URL, RemoteUpdatedAt: it.UpdatedAt}); err != nil {
			return res, err
		}
		res.Action, res.TodoID = ExtCreated, t.ID
		return res, nil
	case err != nil:
		return res, err
	}

	res.TodoID = link.TodoID
	t, err := db.GetTodo(c.Q, c.UserID, link.TodoID)
	if errors.Is(err, db.ErrNotFound) {
		res.Action, res.TodoID, res.Reason = ExtSkipped, 0, "todo-nya sudah dihapus pengguna"
		return res, nil
	} else if err != nil {
		return res, err
	}
	res.Action = ExtUnchanged
	if it.UpdatedAt == "" || it.UpdatedAt != link.RemoteUpdatedAt {
		in := TodoInput{}
		if title := strings.ReplaceAll(clean(it.Title), "\n", " "); title != "" && title != t.Title {
			in.Title = &title
		}
		if it.DueDate != nil {
			if due := clean(*it.DueDate); due != t.DueDate {
				in.DueDate = &due
			}
		}
		if in.Title != nil || in.DueDate != nil {
			if t, err = UpdateTodo(c, t.ID, in); err != nil {
				return res, err
			}
			res.Action = ExtUpdated
		}
		if it.Done && t.Status == StatusOpen {
			if _, err := CompleteTodo(c, t.ID); err != nil {
				return res, err
			}
			res.Action = ExtCompleted
		}
	}
	// Link diperbarui terakhir: kalau perubahan todo gagal, item dicoba lagi di impor berikutnya.
	link.Key, link.URL, link.RemoteUpdatedAt = it.Key, it.URL, it.UpdatedAt
	if err := db.UpdateExternalLink(c.Q, link); err != nil {
		return res, err
	}
	return res, nil
}

func optional(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}
