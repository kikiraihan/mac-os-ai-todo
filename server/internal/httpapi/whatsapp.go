package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aitodo/server/internal/scheduler"
	"aitodo/server/internal/whatsapp"
)

// whatsappTest: POST /api/whatsapp/test — kirim pesan tes ke semua nomor WhatsApp pengguna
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
	if len(p.WANumbers) == 0 {
		writeErr(w, http.StatusBadRequest, "isi dan simpan nomor WhatsApp dulu")
		return
	}
	if !s.waLimit.allow("wa:"+strconv.FormatInt(u.ID, 10), 5, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "terlalu sering mengirim tes, coba lagi nanti")
		return
	}
	text := "✅ Tes notifikasi AI Todo. Nomor ini akan menerima pesan rutin & pengingat."
	if base := strings.TrimRight(s.Cfg.PublicURL, "/"); base != "" {
		text += "\n\n👉 " + base + "/pengaturan"
	}
	sent := 0
	var failed []string
	for _, n := range p.WANumbers {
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
