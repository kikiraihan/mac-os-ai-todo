package httpapi

import (
	"context"
	"encoding/json"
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
	if s.WA.GroupsEnabled() {
		groups = p.WAGroupIDs()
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
		writeErr(w, http.StatusFailedDependency, "gagal mengirim — "+failed[0])
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent": sent, "failed": failed})
}

// waInfo: bagian "whatsapp" di GET /api/me — aktif untuk akun ini, dan boleh menambah grup tujuan lewat tautan undangan.
func (s *Server) waInfo(u db.User) map[string]any {
	on := s.WA.Allowed(u.Username)
	return map[string]any{"enabled": on, "groups": on && s.WA.GroupsEnabled(), "maxGroups": whatsapp.MaxGroups}
}

// keepWAGroups: PUT /api/me/prefs hanya boleh menyisakan / menghapus grup yang sudah ditambahkan (lewat tautan,
// POST /api/whatsapp/groups) — bukan menambah ID grup sembarang.
func keepWAGroups(cur []scheduler.WAGroup, ids []string) ([]scheduler.WAGroup, error) {
	out := []scheduler.WAGroup{}
	seen := map[string]bool{}
	for _, id := range ids {
		if id = strings.TrimSpace(id); id == "" || seen[id] {
			continue
		}
		found := false
		for _, g := range cur {
			if g.ID == id {
				out, found = append(out, g), true
				break
			}
		}
		if !found {
			return nil, errors.New("grup WhatsApp baru ditambahkan lewat tautan undangan")
		}
		seen[id] = true
	}
	return out, nil
}

func waGroupsValue(list []scheduler.WAGroup) string {
	if len(list) == 0 {
		return ""
	}
	raw, _ := json.Marshal(list)
	return string(raw)
}

// whatsappJoinGroup: POST /api/whatsapp/groups — {"link": "https://chat.whatsapp.com/…"}. Nomor pengirim AI Todo
// bergabung ke grup lewat tautan undangan itu, lalu grup jadi tujuan pesan pengguna ini (maks. whatsapp.MaxGroups).
// Punya tautan undangan = berhak memasukkan anggota ke grup itu. Isi todo di grup bawaannya disembunyikan (waGroupContent).
func (s *Server) whatsappJoinGroup(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if !s.WA.Allowed(u.Username) {
		writeErr(w, http.StatusNotImplemented, "notifikasi WhatsApp belum diaktifkan di server")
		return
	}
	if !s.WA.GroupsEnabled() {
		writeErr(w, http.StatusForbidden, "kirim ke grup WhatsApp dimatikan admin")
		return
	}
	var in struct {
		Link string `json:"link"`
	}
	if !decode(w, r, &in) {
		return
	}
	code, ok := whatsapp.InviteCode(in.Link)
	if !ok {
		writeErr(w, http.StatusBadRequest, "tempel tautan undangan grup, mis. https://chat.whatsapp.com/AbCd…")
		return
	}
	m, err := s.DB.GetUserSettings(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	p := scheduler.PrefsFrom(m)
	if len(p.WAGroups) >= whatsapp.MaxGroups {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("maksimal %d grup WhatsApp — hapus salah satu dulu", whatsapp.MaxGroups))
		return
	}
	if !s.waLimit.allow("wa-join:"+strconv.FormatInt(u.ID, 10), 10, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "terlalu sering menambah grup, coba lagi nanti")
		return
	}
	ctx, cancel := waCtx(r)
	defer cancel()
	g, err := s.WA.JoinGroup(ctx, code)
	if errors.Is(err, whatsapp.ErrBadInvite) {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeWAErr(w, err)
		return
	}
	// Ambil ulang: bisa saja berubah selama menunggu WAHA.
	if m, err = s.DB.GetUserSettings(u.ID); err != nil {
		fail(w, err)
		return
	}
	p = scheduler.PrefsFrom(m)
	added := true
	for i, x := range p.WAGroups {
		if x.ID == g.ID {
			p.WAGroups[i].Name, added = g.Name, false
		}
	}
	if added {
		if len(p.WAGroups) >= whatsapp.MaxGroups {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("maksimal %d grup WhatsApp", whatsapp.MaxGroups))
			return
		}
		p.WAGroups = append(p.WAGroups, scheduler.WAGroup{ID: g.ID, Name: g.Name})
	}
	if err := s.DB.SetUserSetting(u.ID, scheduler.KeyWAGroups, waGroupsValue(p.WAGroups)); err != nil {
		fail(w, err)
		return
	}
	s.Hub.Bump(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"group": g, "added": added, "prefs": p})
}
