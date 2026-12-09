package httpapi

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"aitodo/server/internal/core"
	"aitodo/server/internal/db"
	"aitodo/server/internal/schedule"
	"aitodo/server/internal/scheduler"
	"aitodo/server/internal/whatsapp"
)

const (
	cookieName  = "aitodo_session"
	tokenPrefix = "ait_"

	webSessionTTL    = 30 * 24 * time.Hour
	deviceSessionTTL = 365 * 24 * time.Hour
	touchEvery       = time.Hour

	MinPasswordLen = 10

	loginFailsPerIP     = 5
	loginFailWindow     = 15 * time.Minute
	loginFailsGlobal    = 100
	loginGlobalWindow   = time.Hour
	maxSessionsPerUser  = 30
	bcryptCost          = 12
	maxDisplayNameChars = 60
)

// dummyHash dipakai saat username tidak ada supaya waktu respons sama
// (tidak membocorkan username mana yang terdaftar).
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcryptCost)

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcryptCost)
	return string(b), err
}

func CheckPassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return &core.ValidationError{Msg: "password minimal 10 karakter"}
	}
	if len(pw) > 72 {
		return &core.ValidationError{Msg: "password maksimal 72 byte"}
	}
	return nil
}

func newToken() (token, hash string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	token = tokenPrefix + base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token)
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// authenticate membaca token dari Authorization: Bearer (aplikasi Mac) atau
// cookie (browser/PWA). Server hanya menyimpan hash token.
func (s *Server) authenticate(w http.ResponseWriter, r *http.Request) (db.Session, db.User, bool) {
	token := bearer(r)
	fromCookie := false
	if token == "" {
		c, err := r.Cookie(cookieName)
		if err != nil {
			return db.Session{}, db.User{}, false
		}
		token, fromCookie = c.Value, true
	}
	if !strings.HasPrefix(token, tokenPrefix) || len(token) > 100 {
		return db.Session{}, db.User{}, false
	}
	sess, user, err := s.DB.SessionByTokenHash(hashToken(token))
	// Akun pengguna selalu role "user"; selain itu ditolak (pertahanan berlapis, lihat adminauth.go).
	// Token MCP hanya berlaku di /mcp (mcp.go) — tidak bisa dipakai untuk /api/ (chat, ingatan, pengaturan).
	if err != nil || user.Disabled || user.Role != db.RoleUser || sess.Kind == db.SessionMCP {
		if fromCookie {
			s.clearCookie(w)
		}
		return db.Session{}, db.User{}, false
	}
	if last, err := db.ParseStamp(sess.LastSeenAt); err == nil && time.Since(last) > touchEvery {
		ttl := webSessionTTL
		if sess.Kind == db.SessionDevice {
			ttl = deviceSessionTTL
		}
		exp := time.Now().Add(ttl)
		s.DB.TouchSession(sess.ID, db.Stamp(exp))
		if fromCookie {
			s.setCookie(w, token, exp)
		}
	}
	return sess, user, true
}

func (s *Server) setCookie(w http.ResponseWriter, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", Expires: exp, MaxAge: int(time.Until(exp).Seconds()),
		HttpOnly: true, Secure: s.Cfg.SecureCookies, SameSite: http.SameSiteStrictMode})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: s.Cfg.SecureCookies, SameSite: http.SameSiteStrictMode})
}

func userAgent(r *http.Request) string {
	ua := r.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	return ua
}

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Device   string `json:"device"` // hanya /api/login/device: nama perangkat, mis. "MacBook"
}

// checkLogin memeriksa username & password dengan batas percobaan per IP dan
// global. ok=false berarti respons sudah ditulis.
func (s *Server) checkLogin(w http.ResponseWriter, r *http.Request, in loginInput) (db.User, bool) {
	ip := s.clientIP(r)
	if s.loginLimit.count("ip:"+ip, loginFailWindow) >= loginFailsPerIP ||
		s.loginLimit.count("global", loginGlobalWindow) >= loginFailsGlobal {
		writeErr(w, http.StatusTooManyRequests, "terlalu banyak percobaan gagal, coba lagi 15 menit lagi")
		return db.User{}, false
	}
	user, err := s.DB.GetUserByUsername(strings.TrimSpace(in.Username))
	hash := string(dummyHash)
	if err == nil {
		hash = user.PasswordHash
	} else if !errors.Is(err, db.ErrNotFound) {
		fail(w, err)
		return db.User{}, false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil || err != nil || user.Disabled {
		s.loginLimit.add("ip:" + ip)
		s.loginLimit.add("global")
		writeErr(w, http.StatusUnauthorized, "username atau password salah")
		return db.User{}, false
	}
	return user, true
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decode(w, r, &in) {
		return
	}
	user, ok := s.checkLogin(w, r, in)
	if !ok {
		return
	}
	token, th := newToken()
	exp := time.Now().Add(webSessionTTL)
	if _, err := s.DB.CreateSession(db.Session{UserID: user.ID, Kind: db.SessionWeb, Name: "Browser", UserAgent: userAgent(r),
		ExpiresAt: db.Stamp(exp)}, th); err != nil {
		fail(w, err)
		return
	}
	s.setCookie(w, token, exp)
	s.trimSessions(user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

// loginDevice: login untuk aplikasi tanpa cookie (menu bar Mac). Mengembalikan
// token perangkat sekali; server hanya menyimpan hash-nya. Bisa dicabut dari
// Pengaturan → Perangkat seperti token yang dibuat dari web.
func (s *Server) loginDevice(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Device)
	if name == "" {
		name = "Perangkat"
	}
	if utf8.RuneCountInString(name) > 60 {
		writeErr(w, http.StatusBadRequest, "nama perangkat maksimal 60 karakter")
		return
	}
	user, ok := s.checkLogin(w, r, in)
	if !ok {
		return
	}
	token, th := newToken()
	sess, err := s.DB.CreateSession(db.Session{UserID: user.ID, Kind: db.SessionDevice, Name: name, UserAgent: userAgent(r),
		ExpiresAt: db.Stamp(time.Now().Add(deviceSessionTTL))}, th)
	if err != nil {
		fail(w, err)
		return
	}
	s.trimSessions(user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user, "session": sess})
}

// trimSessions membuang sesi tertua kalau terlalu banyak.
func (s *Server) trimSessions(userID int64) {
	ss, err := s.DB.ListSessions(userID)
	if err != nil || len(ss) <= maxSessionsPerUser {
		return
	}
	for _, x := range ss[maxSessionsPerUser:] {
		s.DB.DeleteSession(userID, x.ID)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.DB.DeleteSession(userOf(r).ID, sessionOf(r).ID)
	s.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	m, err := s.DB.GetUserSettings(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":      u,
		"timezone":  s.loc(u).String(),
		"prefs":     scheduler.PrefsFrom(m),
		"ai":        s.Assistant.Info(),
		"whatsapp":  s.waInfo(u),
		"sessionId": sessionOf(r).ID,
		"version":   s.Cfg.Version,
	})
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DisplayName *string `json:"displayName"`
		Timezone    *string `json:"timezone"`
	}
	if !decode(w, r, &in) {
		return
	}
	u := userOf(r)
	if in.DisplayName != nil {
		name := strings.TrimSpace(*in.DisplayName)
		if utf8.RuneCountInString(name) > maxDisplayNameChars {
			writeErr(w, http.StatusBadRequest, "nama tampilan maksimal 60 karakter")
			return
		}
		u.DisplayName = name
	}
	if in.Timezone != nil {
		tz := strings.TrimSpace(*in.Timezone)
		if tz != "" {
			if _, err := time.LoadLocation(tz); err != nil || len(tz) > 64 {
				writeErr(w, http.StatusBadRequest, "zona waktu tidak dikenal")
				return
			}
		}
		u.Timezone = tz
	}
	if err := s.DB.UpdateUser(u); err != nil {
		fail(w, err)
		return
	}
	s.Hub.Bump(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !decode(w, r, &in) {
		return
	}
	u := userOf(r)
	ip := s.clientIP(r)
	if s.loginLimit.count("ip:"+ip, loginFailWindow) >= loginFailsPerIP {
		writeErr(w, http.StatusTooManyRequests, "terlalu banyak percobaan gagal, coba lagi nanti")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Current)) != nil {
		s.loginLimit.add("ip:" + ip)
		writeErr(w, http.StatusBadRequest, "password lama salah")
		return
	}
	if err := CheckPassword(in.New); err != nil {
		fail(w, err)
		return
	}
	hash, err := HashPassword(in.New)
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.DB.SetPassword(u.ID, hash); err != nil {
		fail(w, err)
		return
	}
	// Keluarkan perangkat lain; sesi ini tetap.
	s.DB.DeleteUserSessions(u.ID, sessionOf(r).ID)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) updatePrefs(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	curMap, err := s.DB.GetUserSettings(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	p := scheduler.PrefsFrom(curMap)
	var in struct {
		BriefTime      *string           `json:"briefTime"`
		NudgeTime      *string           `json:"nudgeTime"`
		HideContent    *bool             `json:"hideContent"`
		DueNotify      *bool             `json:"dueNotify"`
		DefaultModelID *int64            `json:"defaultModelId"`
		WANumbers      *[]string         `json:"waNumbers"`
		WAMorningTime  *string           `json:"waMorningTime"`
		WAEveningTime  *string           `json:"waEveningTime"`
		WAReminders    *bool             `json:"waReminders"`
		WAGroups       *[]string         `json:"waGroups"`
		WAGroupContent *bool             `json:"waGroupContent"`
		Meegle         *bool             `json:"meegle"`
		MeegleTitle    *core.TitleFormat `json:"meegleTitle"`
		MeegleInfo     *core.InfoFormat  `json:"meegleInfo"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.BriefTime != nil {
		p.BriefTime = *in.BriefTime
	}
	if in.NudgeTime != nil {
		p.NudgeTime = *in.NudgeTime
	}
	if in.HideContent != nil {
		p.HideContent = *in.HideContent
	}
	if in.DueNotify != nil {
		p.DueNotify = *in.DueNotify
	}
	if in.DefaultModelID != nil {
		if *in.DefaultModelID < 0 {
			writeErr(w, http.StatusBadRequest, "id model tidak valid")
			return
		}
		if *in.DefaultModelID > 0 && !s.Assistant.CanSelectModel(*in.DefaultModelID) {
			writeErr(w, http.StatusBadRequest, "model AI tidak tersedia")
			return
		}
		p.DefaultModelID = *in.DefaultModelID
	}
	if in.WANumbers != nil {
		if len(*in.WANumbers) > 0 && !s.WA.Allowed(u.Username) {
			writeErr(w, http.StatusBadRequest, "notifikasi WhatsApp belum diaktifkan di server")
			return
		}
		nums, err := whatsapp.ParseNumbers(*in.WANumbers)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		p.WANumbers = nums
		if p.WANumbers == nil {
			p.WANumbers = []string{}
		}
	}
	if in.WAGroups != nil {
		groups, err := keepWAGroups(p.WAGroups, *in.WAGroups)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		p.WAGroups = groups
	}
	if in.WAGroupContent != nil {
		p.WAGroupContent = *in.WAGroupContent
	}
	if in.WAMorningTime != nil {
		p.WAMorningTime = *in.WAMorningTime
	}
	if in.WAEveningTime != nil {
		p.WAEveningTime = *in.WAEveningTime
	}
	if in.WAReminders != nil {
		p.WAReminders = *in.WAReminders
	}
	if in.Meegle != nil {
		p.Meegle = *in.Meegle
	}
	oldTitle, oldInfo := p.MeegleTitle.String(), p.MeegleInfo.String()
	if in.MeegleInfo != nil {
		p.MeegleInfo = in.MeegleInfo.Normalize()
	}
	if in.MeegleTitle != nil {
		if o := in.MeegleTitle.Owner; !core.ValidOwnerFormat(o) {
			writeErr(w, http.StatusBadRequest, "format nama owner tidak dikenal")
			return
		}
		p.MeegleTitle = in.MeegleTitle.Normalize()
	}
	for _, t := range []string{p.BriefTime, p.NudgeTime, p.WAMorningTime, p.WAEveningTime} {
		if t != "" && !schedule.ValidTime(t) {
			writeErr(w, http.StatusBadRequest, "jam harus HH:MM atau kosong")
			return
		}
	}
	b := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	modelVal := ""
	if p.DefaultModelID > 0 {
		modelVal = strconv.FormatInt(p.DefaultModelID, 10)
	}
	for k, v := range map[string]string{
		scheduler.KeyBriefTime:      p.BriefTime,
		scheduler.KeyNudgeTime:      p.NudgeTime,
		scheduler.KeyHideContent:    b(p.HideContent),
		scheduler.KeyDueNotify:      b(p.DueNotify),
		scheduler.KeyDefaultModelID: modelVal,
		scheduler.KeyWANumbers:      strings.Join(p.WANumbers, ","),
		scheduler.KeyWAMorningTime:  p.WAMorningTime,
		scheduler.KeyWAEveningTime:  p.WAEveningTime,
		scheduler.KeyWAReminders:    b(p.WAReminders),
		scheduler.KeyWAGroups:       waGroupsValue(p.WAGroups),
		scheduler.KeyWAGroupContent: b(p.WAGroupContent),
		scheduler.KeyMeegle:         b(p.Meegle),
		scheduler.KeyMeegleTitle:    p.MeegleTitle.String(),
		scheduler.KeyMeegleInfo:     p.MeegleInfo.String(),
	} {
		if err := s.DB.SetUserSetting(u.ID, k, v); err != nil {
			fail(w, err)
			return
		}
	}
	// Format judul / blok info Meegle berubah → todo Meegle langsung disusun ulang (tanpa menunggu sinkron Mac).
	if p.MeegleTitle.String() != oldTitle || p.MeegleInfo.String() != oldInfo {
		if err := s.rerenderMeegle(u, p.MeegleTitle, p.MeegleInfo, curMap[scheduler.KeyMeegleSelf]); err != nil {
			fail(w, err)
			return
		}
	}
	s.Hub.Bump(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{"prefs": p})
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	ss, err := s.DB.ListSessions(userOf(r).ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": ss, "currentId": sessionOf(r).ID})
}

func (s *Server) deleteSession(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	if err := s.DB.DeleteSession(userOf(r).ID, id); err != nil {
		fail(w, err)
		return
	}
	if id == sessionOf(r).ID {
		s.clearCookie(w)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// createDevice membuat token untuk aplikasi Mac (atau klien lain tanpa cookie).
// Token hanya ditampilkan sekali.
func (s *Server) createDevice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Perangkat"
	}
	if utf8.RuneCountInString(name) > 60 {
		writeErr(w, http.StatusBadRequest, "nama perangkat maksimal 60 karakter")
		return
	}
	u := userOf(r)
	token, th := newToken()
	sess, err := s.DB.CreateSession(db.Session{UserID: u.ID, Kind: db.SessionDevice, Name: name,
		ExpiresAt: db.Stamp(time.Now().Add(deviceSessionTTL))}, th)
	if err != nil {
		fail(w, err)
		return
	}
	s.trimSessions(u.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "session": sess})
}
