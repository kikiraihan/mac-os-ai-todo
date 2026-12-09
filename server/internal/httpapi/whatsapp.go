package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aitodo/server/internal/db"
	"aitodo/server/internal/scheduler"
	"aitodo/server/internal/whatsapp"
)

// whatsappTest: POST /api/whatsapp/test — kirim pesan tes ke semua nomor & grup WhatsApp pengguna
// (Pengaturan → WhatsApp → Kirim tes). Langsung (bukan antrean) supaya kesalahan WAHA terlihat.
func (s *Server) whatsappTest(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if !s.WA.Allowed(u.Username) {
		writeErr(w, http.StatusNotImplemented, "notifikasi WhatsApp belum diaktifkan di server")
		return
	}
	m, err := s.DB.GetUserSettings(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	p := scheduler.PrefsFrom(m)
	var groups []string
	for _, g := range p.WAGroups {
		if s.WA.GroupAllowed(g) {
			groups = append(groups, g)
		}
	}
	if len(p.WANumbers)+len(groups) == 0 {
		writeErr(w, http.StatusBadRequest, "isi dan simpan nomor / grup WhatsApp dulu")
		return
	}
	if !s.waLimit.allow("wa:"+strconv.FormatInt(u.ID, 10), 5, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "terlalu sering mengirim tes, coba lagi nanti")
		return
	}
	text := "✅ Tes notifikasi AI Todo. Nomor ini akan menerima pesan rutin & pengingat."
	groupText := "✅ Tes notifikasi AI Todo. Grup ini akan menerima pesan rutin & pengingat."
	if base := strings.TrimRight(s.Cfg.PublicURL, "/"); base != "" {
		text += "\n\n👉 " + base + "/pengaturan"
	}
	sent := 0
	var failed []string
	for _, n := range append(append([]string(nil), p.WANumbers...), groups...) {
		text := text
		if whatsapp.ValidGroupID(n) {
			text = groupText // tanpa tautan pengaturan: dibaca semua anggota grup
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		err := s.WA.Send(ctx, u.ID, "test", n, text)
		cancel()
		if err != nil {
			failed = append(failed, whatsapp.Mask(n)+": "+err.Error())
			continue
		}
		sent++
	}
	if sent == 0 {
		writeErr(w, http.StatusBadGateway, "gagal mengirim — "+failed[0])
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent": sent, "failed": failed})
}

// waInfo: bagian "whatsapp" di GET /api/me — aktif untuk akun ini, dan grup yang dibuka admin sebagai tujuan
// (hanya ID & nama; kosong = fitur grup mati).
func (s *Server) waInfo(u db.User) map[string]any {
	on := s.WA.Allowed(u.Username)
	groups := []whatsapp.Group{}
	if on {
		groups = s.WA.Groups()
	}
	return map[string]any{"enabled": on, "groups": groups, "maxGroups": whatsapp.MaxGroups}
}

// parseWAGroups merapikan grup tujuan pengguna: hanya grup yang dibuka admin, tanpa duplikat, maks. whatsapp.MaxGroups.
func (s *Server) parseWAGroups(u db.User, raw []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, id := range raw {
		if id = strings.TrimSpace(id); id == "" || seen[id] {
			continue
		}
		if !s.WA.Allowed(u.Username) {
			return nil, errors.New("notifikasi WhatsApp belum diaktifkan di server")
		}
		if !s.WA.GroupAllowed(id) {
			return nil, errors.New("grup WhatsApp tidak tersedia — pilih dari daftar")
		}
		seen[id] = true
		out = append(out, id)
	}
	if len(out) > whatsapp.MaxGroups {
		return nil, fmt.Errorf("maksimal %d grup WhatsApp", whatsapp.MaxGroups)
	}
	return out, nil
}
