package core

import (
	"encoding/json"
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
//   - Judul, tenggat & blok info (tautan, state, node owner — di detail, di antara baris "----- sync from … -----"
//     dan "----- end sync -----"; catatan pengguna di atas & bawahnya) milik layanan luar:
//     selalu disamakan dengan data terbaru (hanya ditulis kalau berbeda).
//   - Sisa detail, kategori, prioritas: hanya diisi saat todo dibuat, sesudahnya milik pengguna.
//   - Selesai di sana → todo diselesaikan; dibuka lagi di sana tidak membuka todo
//     (selesai di AI Todo tetap selesai).
//   - Todo yang dihapus pengguna tidak diimpor ulang.

const (
	ProviderMeegle = "meegle"

	MaxExternalID   = 100
	MaxExternalKey  = 40
	MaxExternalURL  = 500
	MaxExternalInfo = 1000
)

var ExternalProviders = map[string]string{ProviderMeegle: "Meegle"}

// ExternalItem adalah satu item dari layanan luar.
type ExternalItem struct {
	ExternalID string `json:"external_id"`
	Key        string `json:"key"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	Notes      string `json:"notes"`
	// Info: blok detail milik layanan luar (mis. tautan, "state: …", "node owner: …"), ditulis di awal detail
	// todo dan diperbarui tiap impor; catatan pengguna di bawahnya tidak disentuh.
	Info string `json:"info"`
	// DueDate: nil = tidak dikirim (tenggat todo tidak disentuh), "" = hapus tenggat.
	DueDate  *string `json:"due_date"`
	Priority string  `json:"priority"`
	List     string  `json:"list"`
	Done     bool    `json:"done"`
	// UpdatedAt: stempel perubahan terakhir di layanan luar (bebas formatnya), disimpan untuk referensi.
	UpdatedAt string `json:"updated_at"`
	// Parts: bagian judul (hanya dari sinkron Mac, bukan MCP); disimpan supaya judul bisa disusun ulang
	// saat format judul diubah. Title tetap judul yang dipakai (sudah disusun pemanggil).
	Parts *ExternalParts `json:"-"`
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
	it.Info = clean(it.Info)
	if utf8.RuneCountInString(it.Info) > MaxExternalInfo {
		return invalid("info maksimal %d karakter", MaxExternalInfo)
	}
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
		notes := withInfo(clean(it.Notes), "", it.Info, syncMarker(provider), SyncEndMarker)
		t, err := CreateTodo(&cc, TodoInput{Title: &it.Title, Notes: &notes, List: &list, Priority: optional(it.Priority),
			DueDate: it.DueDate})
		if err != nil {
			return res, err
		}
		if _, err := db.InsertExternalLink(c.Q, db.ExternalLink{UserID: c.UserID, TodoID: t.ID, Provider: provider,
			ExternalID: it.ExternalID, Key: it.Key, URL: it.URL, RemoteUpdatedAt: it.UpdatedAt, InfoBlock: it.Info,
			Parts: partsJSON(it.Parts)}); err != nil {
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
	// Selalu bandingkan dengan data terbaru (state / node owner bisa berubah tanpa updated_at ikut berubah);
	// hanya field yang berbeda yang ditulis, jadi impor berulang tanpa perubahan tidak menyentuh todo.
	res.Action = ExtUnchanged
	in := TodoInput{}
	if title := strings.ReplaceAll(clean(it.Title), "\n", " "); title != "" && title != t.Title {
		in.Title = &title
	}
	if it.DueDate != nil {
		if due := clean(*it.DueDate); due != t.DueDate {
			in.DueDate = &due
		}
	}
	if notes := withInfo(t.Notes, link.InfoBlock, it.Info, syncMarker(provider), SyncEndMarker); notes != t.Notes {
		in.Notes = &notes
	}
	if in.Title != nil || in.DueDate != nil || in.Notes != nil {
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
	// Link diperbarui terakhir: kalau perubahan todo gagal, item dicoba lagi di impor berikutnya.
	link.Key, link.URL, link.RemoteUpdatedAt, link.InfoBlock = it.Key, it.URL, it.UpdatedAt, it.Info
	link.Parts = partsJSON(it.Parts)
	if err := db.UpdateExternalLink(c.Q, link); err != nil {
		return res, err
	}
	return res, nil
}

// SyncEndMarker: baris penutup blok info layanan luar di detail todo.
const SyncEndMarker = "----- end sync -----"

// syncMarker: baris pembuka blok info layanan luar di detail todo, mis. "----- sync from meegle -----".
// Hanya isi di antara pembuka & penutup yang ditulis ulang tiap sinkron; teks di atas & di bawahnya milik pengguna.
func syncMarker(provider string) string {
	return "----- sync from " + strings.ToLower(ExternalProviders[provider]) + " -----"
}

// withInfo menaruh blok info terbaru di detail todo di antara baris pembuka (start) & penutup (end):
//   - Pasangan pembuka→penutup yang utuh (tanpa pembuka lain di antaranya; kalau ada beberapa, yang terakhir):
//     hanya isi di antaranya yang diganti. Teks di atas & di bawahnya tidak disentuh.
//   - Tidak ada pasangan utuh (garis terhapus / rusak): TIDAK ada yang dihapus — blok baru ditambahkan utuh di
//     bawah; sisa blok lama tetap ada supaya catatan pengguna tidak pernah hilang. Pengecualian yang pasti aman:
//     detail format lama yang diawali persis blok info terakhir (≤0.33: blok di awal; atau "pembuka + blok" tanpa
//     penutup) — blok lama itu dibuang dulu.
//   - newBlock kosong: blok (beserta garisnya) dihapus.
func withInfo(notes, oldBlock, newBlock, start, end string) string {
	block := ""
	if newBlock != "" {
		block = start + "\n" + newBlock + "\n" + end
	}
	if s, e, ok := syncPair(notes, start, end); ok {
		return joinNotes(notes[:s], block, notes[e:])
	}
	user := notes
	if oldBlock != "" {
		for _, legacy := range []string{start + "\n" + oldBlock, oldBlock} {
			if user == legacy || strings.HasPrefix(user, legacy+"\n") {
				user = strings.TrimPrefix(user, legacy)
				break
			}
		}
		// Format sementara "catatan + pembuka + blok" (tanpa penutup) di akhir detail.
		if legacy := "\n" + start + "\n" + oldBlock; strings.HasSuffix(user, legacy) {
			user = strings.TrimSuffix(user, legacy)
		}
	}
	return joinNotes(strings.TrimLeft(user, "\r\n"), block, "")
}

// syncPair: posisi awal baris pembuka & akhir baris penutup dari pasangan utuh terakhir.
func syncPair(notes, start, end string) (int, int, bool) {
	type line struct {
		text     string
		from, to int
	}
	var lines []line
	for off := 0; off <= len(notes); {
		n := strings.IndexByte(notes[off:], '\n')
		to := len(notes)
		if n >= 0 {
			to = off + n
		}
		lines = append(lines, line{strings.TrimRight(notes[off:to], "\r \t"), off, to})
		if n < 0 {
			break
		}
		off = to + 1
	}
	s, e, found, open := 0, 0, false, -1
	for _, l := range lines {
		switch l.text {
		case start:
			open = l.from
		case end:
			if open >= 0 {
				s, e, found, open = open, l.to, true, -1
			}
		}
	}
	return s, e, found
}

// joinNotes menyambung bagian atas, blok & bagian bawah dengan satu baris kosong di antaranya.
func joinNotes(before, block, after string) string {
	var parts []string
	for _, p := range []string{strings.TrimRight(before, " \t\r\n"), block, strings.TrimLeft(after, " \t\r\n")} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "\n\n")
}

func partsJSON(p *ExternalParts) string {
	if p == nil {
		return ""
	}
	b, _ := json.Marshal(p)
	return string(b)
}

func optional(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}
