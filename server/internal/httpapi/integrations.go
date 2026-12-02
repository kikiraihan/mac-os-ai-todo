package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"aitodo/server/internal/core"
	"aitodo/server/internal/db"
	"aitodo/server/internal/meegle"
	"aitodo/server/internal/scheduler"
)

// Sinkron otomatis Meegle dari aplikasi Mac: Mac menjalankan meegle-cli (login pengguna sendiri)
// dan mengirim output mentahnya; server membaca (internal/meegle) lalu mengimpor lewat
// core.UpsertExternalTodo — aturan sama dengan tool MCP sync_external_todos. Server tetap tidak
// menyimpan login Meegle.

const (
	meegleSyncPath     = "/api/integrations/meegle/sync"
	meegleMaxBody      = 4 << 20 // beberapa halaman × 50 item output CLI
	meegleMaxPages     = 20
	meegleMaxItems     = 500
	meegleMaxDetails   = 100
	meegleSyncsPerHour = 30
)

func (s *Server) meegleSync(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Host string            `json:"host"`
		Todo []json.RawMessage `json:"todo"`
		Done []json.RawMessage `json:"done"`
		// Details: output `meegle workitem get` per item (prioritas, node owner, simple_name); opsional.
		Details []json.RawMessage `json:"details"`
		// Me: output `meegle user me` (pengguna sendiri, untuk "sembunyikan owner kalau saya sendiri"); opsional.
		Me json.RawMessage `json:"me"`
	}
	if !decode(w, r, &in) {
		return
	}
	u := userOf(r)
	m, err := s.DB.GetUserSettings(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	if !scheduler.PrefsFrom(m).Meegle {
		writeErr(w, http.StatusBadRequest, "integrasi Meegle belum diaktifkan (Pengaturan → Integrasi Meegle)")
		return
	}
	in.Host = strings.ToLower(strings.TrimSpace(in.Host))
	if in.Host != "" && !meegle.ValidHost(in.Host) {
		writeErr(w, http.StatusBadRequest, "host Meegle tidak valid")
		return
	}
	if len(in.Todo)+len(in.Done) == 0 || len(in.Todo) > meegleMaxPages || len(in.Done) > meegleMaxPages {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("kirim 1–%d halaman todo/done", meegleMaxPages))
		return
	}
	if len(in.Details) > meegleMaxDetails {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("detail work item maksimal %d", meegleMaxDetails))
		return
	}
	if !s.chatLimit.allow(fmt.Sprintf("meegle:%d", u.ID), meegleSyncsPerHour, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "terlalu sering sinkron Meegle, coba lagi nanti")
		return
	}
	loc := s.loc(u)
	// Halaman todo dulu, lalu done (item yang sama di keduanya = selesai).
	byID := map[string]core.ExternalItem{}
	var order []string
	details := map[string]meegle.Detail{}
	for _, raw := range in.Details {
		if d, ok := meegle.ParseDetail(raw); ok {
			details[d.ID] = d
		}
	}
	var unknown *meegle.Unknown
	pages := 0
	for i, raws := range [][]json.RawMessage{in.Todo, in.Done} {
		for _, raw := range raws {
			items, unk := meegle.Parse(raw, in.Host, loc, i == 1, details)
			if unk != nil && unknown == nil {
				unknown = unk
			}
			pages++
			for _, it := range items {
				if _, seen := byID[it.ExternalID]; !seen {
					order = append(order, it.ExternalID)
				}
				byID[it.ExternalID] = it
			}
		}
	}
	if len(order) == 0 && unknown != nil {
		// Metadata saja: nama field, bukan isinya.
		log.Printf("meegle: pengguna %d format output tidak dikenali, field: %s", u.ID, strings.Join(unknown.Keys, ","))
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "format output meegle-cli tidak dikenali — laporkan ke pengembang AI Todo", "keys": unknown.Keys})
		return
	}
	if len(order) > meegleMaxItems {
		order = order[:meegleMaxItems]
	}
	// Pengguna sendiri di Meegle: dari `user me` kalau dikirim (disimpan), kalau tidak pakai yang tersimpan.
	selfRaw := m[scheduler.KeyMeegleSelf]
	if len(in.Me) > 0 {
		if me, ok := meegle.ParseSelf(in.Me); ok {
			b, _ := json.Marshal(me)
			selfRaw = string(b)
		}
	}
	self := parseSelf(selfRaw)
	format := core.ParseTitleFormat(m[scheduler.KeyMeegleTitle])
	counts := map[string]int{}
	err = s.DB.Tx(func(tx *sql.Tx) error {
		c := &core.Ctx{Q: tx, UserID: u.ID, Loc: loc, Source: core.ProviderMeegle}
		for _, id := range order {
			it := byID[id]
			if it.Parts != nil {
				it.Title = core.RenderTitle(*it.Parts, format, self)
			}
			// Tautan tiket tidak boleh hilang hanya karena `workitem get` item ini gagal sekali (atau aplikasi Mac
			// lama tanpa detail): pakai tautan yang sudah tersimpan, tetap di baris pertama blok info.
			if it.URL == "" {
				if l, err := db.GetExternalLink(tx, u.ID, core.ProviderMeegle, id); err == nil && l.URL != "" {
					it.URL = l.URL
					it.Info = strings.TrimSpace(l.URL + "\n" + it.Info)
				}
			}
			res, err := core.UpsertExternalTodo(c, core.ProviderMeegle, it)
			var ve *core.ValidationError
			if errors.As(err, &ve) {
				counts["error"]++
				continue
			} else if err != nil {
				return err
			}
			counts[res.Action]++
		}
		return nil
	})
	if err != nil {
		fail(w, err)
		return
	}
	summary := meegleSummary(counts)
	now := db.Now()
	s.DB.SetUserSetting(u.ID, scheduler.KeyMeegleLastSync, now)
	s.DB.SetUserSetting(u.ID, scheduler.KeyMeegleLastSummary, summary)
	if selfRaw != m[scheduler.KeyMeegleSelf] {
		s.DB.SetUserSetting(u.ID, scheduler.KeyMeegleSelf, selfRaw)
	}
	log.Printf("meegle: pengguna %d sinkron %d halaman, %d item: %v", u.ID, pages, len(order), counts)
	s.Hub.Bump(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"counts": counts, "items": len(order), "summary": summary, "lastSync": now})
}

// parseSelf: pengguna sendiri di Meegle yang tersimpan (JSON core.ExternalPerson); kosong kalau belum ada.
func parseSelf(raw string) core.ExternalPerson {
	var p core.ExternalPerson
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &p)
	}
	return p
}

// retitleMeegle menyusun ulang judul semua todo Meegle pengguna dengan format baru (satu transaksi).
func (s *Server) retitleMeegle(u db.User, f core.TitleFormat, selfRaw string) error {
	return s.DB.Tx(func(tx *sql.Tx) error {
		c := &core.Ctx{Q: tx, UserID: u.ID, Loc: s.loc(u), Source: core.ProviderMeegle}
		n, err := core.RetitleExternal(c, core.ProviderMeegle, f, parseSelf(selfRaw))
		if n > 0 {
			log.Printf("meegle: pengguna %d format judul diubah, %d todo disusun ulang", u.ID, n)
		}
		return err
	})
}

// meegleSummary: ringkasan pendek untuk Pengaturan, mis. "2 baru · 1 diperbarui".
func meegleSummary(c map[string]int) string {
	var parts []string
	for _, p := range []struct{ key, label string }{
		{core.ExtCreated, "baru"}, {core.ExtUpdated, "diperbarui"}, {core.ExtCompleted, "selesai"}, {"error", "gagal"},
	} {
		if c[p.key] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c[p.key], p.label))
		}
	}
	if len(parts) == 0 {
		return "tidak ada perubahan"
	}
	return strings.Join(parts, " · ")
}
