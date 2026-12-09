package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"aitodo/server/internal/db"
	"aitodo/server/internal/whatsapp"
)

// Admin → WhatsApp: koneksi WAHA, session pengirim, scan QR, kirim tes, dan log pesan (pola WahaSettings +
// WhatsAppSimulator di katilidev). Alamat & API key WAHA tetap hanya dari environment; yang bisa diatur admin
// hanya session pengirim (bukan rahasia).
//
// WAHA dipakai bersama katilidev di VM yang sama: session yang tidak dibuat dari sini (mis. "default" milik
// katilidev) hanya bisa dilihat & dipilih — stop / restart / logout / hapus hanya untuk session buatan AI Todo
// (settingWAOwned), supaya admin AI Todo tidak memutus WhatsApp katilidev.

const (
	settingWASession = "wa_session"        // session pengirim pilihan admin ("" = WAHA_SESSION)
	settingWAOwned   = "wa_owned_sessions" // session yang dibuat dari admin AI Todo, dipisah koma
	// Akses pengguna (admin → WhatsApp → Akses pengguna): "all" = semua pengguna, "list" = hanya settingWAUsers,
	// "" = belum pernah diatur admin → ikut WAHA_USERS dari environment.
	settingWAAccess = "wa_access"
	settingWAUsers  = "wa_users" // username dipisah koma (huruf kecil)
	// Grup yang boleh dipilih pengguna sebagai tujuan (admin → WhatsApp → Grup), JSON [{id, name}]. Kosong = fitur grup mati.
	settingWAGroups = "wa_groups"
)

// LoadWhatsAppSession: dipanggil saat server mulai — session & akses pengguna pilihan admin menimpa
// WAHA_SESSION / WAHA_USERS.
func (s *Server) LoadWhatsAppSession() {
	if s.WA == nil {
		return
	}
	if v, _ := s.DB.GetSetting(settingWASession); whatsapp.ValidSession(v) {
		s.WA.SetSession(v)
	}
	if v, _ := s.DB.GetSetting(settingWAGroups); v != "" {
		var list []whatsapp.Group
		if json.Unmarshal([]byte(v), &list) == nil {
			s.WA.SetGroups(list)
		}
	}
	switch mode, _ := s.DB.GetSetting(settingWAAccess); mode {
	case "all":
		s.WA.SetUsers(true, nil)
	case "list":
		v, _ := s.DB.GetSetting(settingWAUsers)
		s.WA.SetUsers(false, whatsapp.SplitUsers(v))
	}
}

// waAccess: akses yang berlaku sekarang untuk halaman admin.
func (s *Server) waAccess() map[string]any {
	all, names := s.WA.Users()
	mode, _ := s.DB.GetSetting(settingWAAccess)
	source := "admin"
	if mode == "" {
		source = "env" // belum pernah diatur dari admin
	}
	envAll := s.WA.EnvUsers == nil
	envNames := []string{}
	for n := range s.WA.EnvUsers {
		envNames = append(envNames, n)
	}
	slices.Sort(envNames)
	return map[string]any{"all": all, "users": names, "source": source, "envAll": envAll, "envUsers": envNames}
}

// PUT /api/admin/whatsapp/access — {"mode": "all"} semua pengguna, {"mode": "list", "users": ["budi"]} hanya yang dipilih,
// {"mode": "env"} kembali ke WAHA_USERS. Berlaku langsung (tanpa restart); pengguna yang dicabut tidak lagi menerima pesan
// WhatsApp dan bagian WhatsApp di pengaturannya hilang (nomornya tetap tersimpan kalau nanti diizinkan lagi).
func (s *Server) adminSetWhatsAppAccess(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	var in struct {
		Mode  string   `json:"mode"`
		Users []string `json:"users"`
	}
	if !decode(w, r, &in) {
		return
	}
	switch in.Mode {
	case "all":
		if err := s.saveWAAccess("all", ""); err != nil {
			fail(w, err)
			return
		}
		s.WA.SetUsers(true, nil)
	case "list":
		names := whatsapp.SplitUsers(strings.Join(in.Users, ","))
		if len(names) > 500 {
			writeErr(w, http.StatusBadRequest, "maksimal 500 pengguna")
			return
		}
		// hanya username yang memang ada
		existing := map[string]bool{}
		all, err := s.DB.ListUsers()
		if err != nil {
			fail(w, err)
			return
		}
		for _, u := range all {
			existing[strings.ToLower(u.Username)] = true
		}
		for _, n := range names {
			if !existing[n] {
				writeErr(w, http.StatusBadRequest, "pengguna tidak ditemukan: "+n)
				return
			}
		}
		if err := s.saveWAAccess("list", strings.Join(names, ",")); err != nil {
			fail(w, err)
			return
		}
		s.WA.SetUsers(false, names)
	case "env":
		if err := s.saveWAAccess("", ""); err != nil {
			fail(w, err)
			return
		}
		s.WA.ResetUsers()
	default:
		writeErr(w, http.StatusBadRequest, "mode harus all, list, atau env")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access": s.waAccess()})
}

// GET /api/admin/whatsapp/groups — grup yang dibuka untuk pengguna + grup yang diikuti nomor pengirim (session aktif).
// Hanya ID & nama grup (tanpa anggota / pesan).
func (s *Server) adminWhatsAppGroups(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	out := map[string]any{"allowed": s.WA.Groups(), "available": []whatsapp.Group{}, "session": s.WA.Session(), "max": whatsapp.MaxAllowedGroups}
	ctx, cancel := waCtx(r)
	defer cancel()
	if list, err := s.WA.SessionGroups(ctx); err != nil {
		out["error"] = err.Error()
	} else {
		out["available"] = list
	}
	writeJSON(w, http.StatusOK, out)
}

// PUT /api/admin/whatsapp/groups — {"ids": ["1203…@g.us"]} grup yang boleh dipilih pengguna sebagai tujuan. [] = fitur grup mati.
// Grup baru harus diikuti nomor pengirim (dicek ke WAHA; nama diambil dari sana). Grup yang sudah dibuka boleh tetap,
// walau WAHA sedang tidak terjangkau. Grup yang ditutup langsung berhenti menerima pesan.
func (s *Server) adminSetWhatsAppGroups(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if !decode(w, r, &in) {
		return
	}
	ids := []string{}
	seen := map[string]bool{}
	for _, id := range in.IDs {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			if !whatsapp.ValidGroupID(id) {
				writeErr(w, http.StatusBadRequest, "ID grup tidak valid: "+id)
				return
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) > whatsapp.MaxAllowedGroups {
		writeErr(w, http.StatusBadRequest, "maksimal "+strconv.Itoa(whatsapp.MaxAllowedGroups)+" grup")
		return
	}
	names := map[string]string{}
	for _, g := range s.WA.Groups() {
		names[g.ID] = g.Name
	}
	var available []whatsapp.Group
	var waErr error
	for _, id := range ids {
		if _, ok := names[id]; ok {
			continue
		}
		if available == nil && waErr == nil {
			ctx, cancel := waCtx(r)
			available, waErr = s.WA.SessionGroups(ctx)
			cancel()
		}
		if waErr != nil {
			writeWAErr(w, waErr)
			return
		}
		found := false
		for _, g := range available {
			if g.ID == id {
				names[id], found = g.Name, true
				break
			}
		}
		if !found {
			writeErr(w, http.StatusBadRequest, "nomor pengirim bukan anggota grup "+id)
			return
		}
	}
	// Nama grup yang sudah dibuka ikut diperbarui kalau daftar WAHA sudah diambil.
	for _, g := range available {
		if _, ok := names[g.ID]; ok {
			names[g.ID] = g.Name
		}
	}
	list := []whatsapp.Group{}
	for _, id := range ids {
		list = append(list, whatsapp.Group{ID: id, Name: names[id]})
	}
	raw, _ := json.Marshal(list)
	if len(list) == 0 {
		raw = nil
	}
	if err := s.DB.SetSetting(settingWAGroups, string(raw)); err != nil {
		fail(w, err)
		return
	}
	s.WA.SetGroups(list)
	writeJSON(w, http.StatusOK, map[string]any{"allowed": s.WA.Groups()})
}

func (s *Server) saveWAAccess(mode, users string) error {
	if err := s.DB.SetSetting(settingWAAccess, mode); err != nil {
		return err
	}
	return s.DB.SetSetting(settingWAUsers, users)
}

// RecordWhatsApp: pencatat hasil kirim (whatsapp.Client.OnSent) → tabel wa_messages, nomor / ID grup disamarkan.
func (s *Server) RecordWhatsApp(r whatsapp.Result) {
	m := db.WAMessage{UserID: r.UserID, Kind: r.Kind, Recipient: whatsapp.Mask(r.To), Session: r.Session, OK: r.Err == nil,
		Chars: r.Chars, LatencyMs: int(r.Latency.Milliseconds())}
	if r.Err != nil {
		m.Error = r.Err.Error()
	}
	_ = s.DB.InsertWAMessage(m)
}

func (s *Server) waOwned() []string {
	v, _ := s.DB.GetSetting(settingWAOwned)
	var out []string
	for _, n := range strings.Split(v, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

func (s *Server) setWAOwned(names []string) error {
	return s.DB.SetSetting(settingWAOwned, strings.Join(names, ","))
}

// waReady: 501 bila WAHA belum dipasang di server.
func (s *Server) waReady(w http.ResponseWriter) bool {
	if s.WA == nil {
		writeErr(w, http.StatusNotImplemented, "WhatsApp belum diatur di server (WAHA_BASE_URL kosong)")
		return false
	}
	return true
}

// writeWAErr: penolakan WAHA Core (hanya session "default") = 422 dengan penjelasan; selain itu 502
// (WAHA tidak terjangkau / membalas error).
func writeWAErr(w http.ResponseWriter, err error) {
	if errors.Is(err, whatsapp.ErrCoreOnlyDefault) {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeErr(w, http.StatusBadGateway, err.Error())
}

func waCtx(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 20*time.Second)
}

type adminWASession struct {
	whatsapp.Session
	Owned  bool `json:"owned"`  // dibuat dari admin AI Todo → boleh stop / logout / hapus
	Active bool `json:"active"` // dipakai AI Todo mengirim sekarang
}

// GET /api/admin/whatsapp — koneksi, session aktif, daftar session di WAHA, statistik 7 hari.
func (s *Server) adminWhatsApp(w http.ResponseWriter, r *http.Request) {
	sent, failed, _ := s.DB.WAMessageStats(time.Now().AddDate(0, 0, -7))
	out := map[string]any{"configured": s.WA != nil, "sent7d": sent, "failed7d": failed, "sessions": []adminWASession{}}
	if s.WA == nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["baseUrl"] = s.WA.BaseURL()
	out["hasKey"] = s.WA.HasKey()
	out["session"] = s.WA.Session()
	out["envSession"] = s.WA.EnvSession
	access := s.waAccess()
	out["access"] = access
	out["allUsers"] = access["all"]
	out["users"] = access["users"]
	// Daftar akun pengguna untuk dipilih (hanya username / nama — tidak ada data pribadi lain).
	type userRow struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
		Disabled    bool   `json:"disabled"`
	}
	accounts := []userRow{}
	if list, err := s.DB.ListUsers(); err == nil {
		for _, u := range list {
			accounts = append(accounts, userRow{Username: strings.ToLower(u.Username), DisplayName: u.DisplayName, Disabled: u.Disabled})
		}
	}
	out["accounts"] = accounts
	out["groups"] = s.WA.Groups()
	ctx, cancel := waCtx(r)
	defer cancel()
	list, err := s.WA.Sessions(ctx)
	if err != nil {
		out["error"] = err.Error()
	}
	owned := s.waOwned()
	sessions := []adminWASession{}
	for _, x := range list {
		sessions = append(sessions, adminWASession{Session: x, Owned: slices.Contains(owned, x.Name), Active: x.Name == s.WA.Session()})
	}
	out["sessions"] = sessions
	writeJSON(w, http.StatusOK, out)
}

// GET /api/admin/whatsapp/sessions/{name} — status satu session + QR bila menunggu scan.
func (s *Server) adminWhatsAppSession(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	name := r.PathValue("name")
	if !whatsapp.ValidSession(name) {
		writeErr(w, http.StatusBadRequest, "nama session hanya huruf, angka, _ dan -")
		return
	}
	ctx, cancel := waCtx(r)
	defer cancel()
	info, err := s.WA.SessionInfo(ctx, name)
	if errors.Is(err, whatsapp.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"session": adminWASession{Session: whatsapp.Session{Name: name, Status: "NOT_FOUND"},
			Owned: slices.Contains(s.waOwned(), name), Active: name == s.WA.Session()}})
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	out := map[string]any{"session": adminWASession{Session: info, Owned: slices.Contains(s.waOwned(), name), Active: name == s.WA.Session()}}
	if info.Status == "SCAN_QR_CODE" {
		if qr, err := s.WA.QR(ctx, name); err == nil && qr != "" {
			out["qr"] = qr
		} else if err != nil {
			out["qrError"] = err.Error() // tampil di kartu QR, bukan diam-diam "Menunggu QR…"
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// PUT /api/admin/whatsapp/session — {"session": "aitodo"} pilih session pengirim ("" = kembali ke WAHA_SESSION).
func (s *Server) adminSetWhatsAppSession(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	var in struct {
		Session string `json:"session"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Session = strings.TrimSpace(in.Session)
	if in.Session != "" && !whatsapp.ValidSession(in.Session) {
		writeErr(w, http.StatusBadRequest, "nama session hanya huruf, angka, _ dan -")
		return
	}
	if err := s.DB.SetSetting(settingWASession, in.Session); err != nil {
		fail(w, err)
		return
	}
	s.WA.SetSession(in.Session)
	writeJSON(w, http.StatusOK, map[string]string{"session": s.WA.Session()})
}

// POST /api/admin/whatsapp/sessions — {"name": "aitodo"} buat & nyalakan session baru milik AI Todo (lalu scan QR).
func (s *Server) adminCreateWhatsAppSession(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if !whatsapp.ValidSession(in.Name) {
		writeErr(w, http.StatusBadRequest, "nama session hanya huruf, angka, _ dan - (maks. 64)")
		return
	}
	ctx, cancel := waCtx(r)
	defer cancel()
	if _, err := s.WA.SessionInfo(ctx, in.Name); err == nil {
		writeErr(w, http.StatusConflict, "session \""+in.Name+"\" sudah ada di WAHA — pilih saja dari daftar")
		return
	} else if !errors.Is(err, whatsapp.ErrNotFound) {
		writeWAErr(w, err)
		return
	}
	if err := s.WA.StartSession(ctx, in.Name); err != nil {
		writeWAErr(w, err)
		return
	}
	owned := s.waOwned()
	if !slices.Contains(owned, in.Name) {
		owned = append(owned, in.Name)
	}
	if err := s.setWAOwned(owned); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// POST /api/admin/whatsapp/sessions/{name}/{action} — start | stop | restart | logout, hanya session milik AI Todo.
// DELETE /api/admin/whatsapp/sessions/{name} — hapus session milik AI Todo (tidak boleh yang sedang dipakai).
func (s *Server) adminWhatsAppSessionAction(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	name := r.PathValue("name")
	action := r.PathValue("action")
	if r.Method == http.MethodDelete {
		action = "delete"
	}
	if !whatsapp.ValidSession(name) {
		writeErr(w, http.StatusBadRequest, "nama session tidak valid")
		return
	}
	owned := s.waOwned()
	if !slices.Contains(owned, name) {
		writeErr(w, http.StatusForbidden, "session ini bukan buatan AI Todo (dipakai bersama, mis. oleh katilidev) — kelola dari aplikasi pemiliknya")
		return
	}
	ctx, cancel := waCtx(r)
	defer cancel()
	var err error
	switch action {
	case "start":
		err = s.WA.StartSession(ctx, name)
	case "stop", "restart", "logout":
		err = s.WA.SessionAction(ctx, name, action)
	case "delete":
		if name == s.WA.Session() {
			writeErr(w, http.StatusConflict, "session ini sedang dipakai mengirim — pilih session lain dulu")
			return
		}
		err = s.WA.DeleteSession(ctx, name)
		if err == nil || errors.Is(err, whatsapp.ErrNotFound) {
			err = s.setWAOwned(slices.DeleteFunc(owned, func(n string) bool { return n == name }))
		}
	default:
		writeErr(w, http.StatusNotFound, "aksi tidak dikenal")
		return
	}
	if err != nil {
		writeWAErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// POST /api/admin/whatsapp/test — {"number": "0812…", "text": "…"} kirim satu pesan tes lewat session aktif (tercatat di log).
func (s *Server) adminWhatsAppTest(w http.ResponseWriter, r *http.Request) {
	if !s.waReady(w) {
		return
	}
	var in struct {
		Number string `json:"number"`
		Text   string `json:"text"`
	}
	if !decode(w, r, &in) {
		return
	}
	phone, ok := whatsapp.NormalizePhone(in.Number)
	if !ok {
		writeErr(w, http.StatusBadRequest, "nomor WhatsApp tidak valid")
		return
	}
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" {
		in.Text = "✅ Tes WhatsApp dari admin AI Todo."
	}
	if len([]rune(in.Text)) > 2000 {
		writeErr(w, http.StatusBadRequest, "pesan maksimal 2000 karakter")
		return
	}
	if !s.waLimit.allow("wa-admin:"+strconv.FormatInt(adminOf(r).ID, 10), 20, time.Hour) {
		writeErr(w, http.StatusTooManyRequests, "terlalu sering mengirim tes, coba lagi nanti")
		return
	}
	ctx, cancel := waCtx(r)
	defer cancel()
	if err := s.WA.Send(ctx, 0, "admin", phone, in.Text); err != nil {
		writeErr(w, http.StatusBadGateway, "gagal mengirim — "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "to": whatsapp.Mask(phone), "session": s.WA.Session()})
}

// GET /api/admin/whatsapp/messages?q=&kind=&status=ok|error&page=&size= — log pesan (tanpa isi).
func (s *Server) adminWhatsAppMessages(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	f := db.WAMessageFilter{Text: v.Get("q"), Kind: v.Get("kind"), Status: v.Get("status"), Page: atoi(v.Get("page")), Size: atoi(v.Get("size"))}
	items, total, err := s.DB.ListWAMessages(f)
	if err != nil {
		fail(w, err)
		return
	}
	if f.Size <= 0 {
		f.Size = 50
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": max(f.Page, 1), "size": min(f.Size, 200),
		"retentionDays": WAMessageRetentionDays})
}

// WAMessageRetentionDays: log pesan WhatsApp dihapus otomatis setelah sekian hari (housekeeping).
const WAMessageRetentionDays = 30

// POST /api/admin/whatsapp/messages/delete — {"ids": [...]} atau {"all": true}.
func (s *Server) adminDeleteWhatsAppMessages(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int64 `json:"ids"`
		All bool    `json:"all"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !in.All && len(in.IDs) == 0 {
		writeErr(w, http.StatusBadRequest, "pilih baris yang dihapus")
		return
	}
	if len(in.IDs) > 500 {
		writeErr(w, http.StatusBadRequest, "maksimal 500 baris sekali hapus")
		return
	}
	ids := in.IDs
	if in.All {
		ids = nil
	}
	n, err := s.DB.DeleteWAMessages(ids)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"deleted": n})
}
