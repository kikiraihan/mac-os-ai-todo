// Package scheduler membunyikan pengingat, notifikasi tenggat, ringkasan pagi,
// dan dorongan untuk todo yang terlambat.
package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"aitodo/server/internal/core"
	"aitodo/server/internal/db"
	"aitodo/server/internal/push"
)

const (
	tick = 30 * time.Second
	// Kemunculan yang terlewat (server mati) lebih lama dari ini tidak dikirim.
	maxLate = 30 * time.Minute
	// Notifikasi tenggat dikirim sekian menit sebelum jam tenggat.
	dueLead = 10 * time.Minute

	// Pengaturan per pengguna (user_settings).
	KeyBriefTime      = "brief_time"          // "06:30", "" = mati
	KeyNudgeTime      = "nudge_time"          // "19:00", "" = mati
	KeyHideContent    = "hide_content"        // "1" = sembunyikan isi notifikasi
	KeyDueNotify      = "due_notify"          // "0" = jangan beri tahu tenggat
	KeyDefaultModelID = "ai_default_model_id" // id baris ai_models pilihan pengguna; "" / "0" = ikut bawaan admin
	keyLastBrief      = "last_brief_date"
	keyLastNudge      = "last_nudge_date"

	// WhatsApp (lewat WAHA, lihat whatsapp.go). Tanpa nomor tujuan = tidak ada yang dikirim.
	KeyWANumbers     = "wa_numbers"      // "6281…,6285…"
	KeyWAMorningTime = "wa_morning_time" // pesan rutin pagi, "" = mati
	KeyWAEveningTime = "wa_evening_time" // pesan rutin malam (review), "" = mati
	KeyWAReminders   = "wa_reminders"    // "0" = pengingat tidak dikirim ke WhatsApp
	// Grup tujuan (ID …@g.us, hanya dari daftar yang dibuka admin) & isi todo di pesan grup ("1" = tampil; bawaan disembunyikan).
	KeyWAGroups       = "wa_groups"
	KeyWAGroupContent = "wa_group_content"
	keyLastWAMorning  = "last_wa_morning_date"

	// Integrasi Meegle (impor work item lewat MCP, lihat docs/INTEGRASI.md). "1" = aktif.
	KeyMeegle = "integration_meegle"
	// Hasil sinkron otomatis terakhir dari aplikasi Mac (hanya dibaca klien).
	KeyMeegleLastSync    = "meegle_last_sync"    // RFC3339 UTC
	KeyMeegleLastSummary = "meegle_last_summary" // mis. "2 baru · 1 diperbarui"
	// Format judul todo Meegle (JSON core.TitleFormat) & pengguna sendiri di Meegle (JSON core.ExternalPerson,
	// dari `meegle user me` saat sinkron; untuk "sembunyikan owner kalau saya sendiri").
	KeyMeegleTitle = "meegle_title"
	KeyMeegleSelf  = "meegle_self"
	// Format blok info di detail todo Meegle (JSON core.InfoFormat) & permintaan sinkron dari perangkat lain
	// (RFC3339 UTC; aplikasi Mac menjalankan sinkron saat melihat nilai baru).
	KeyMeegleInfo        = "meegle_info"
	KeyMeegleSyncRequest = "meegle_sync_request"
	keyLastWAEvening     = "last_wa_evening_date"

	DefaultBriefTime     = "06:30"
	DefaultNudgeTime     = "19:00"
	DefaultWAMorningTime = "09:00"
	DefaultWAEveningTime = "21:00"
)

// UserPrefs adalah pengaturan notifikasi & asisten seorang pengguna.
type UserPrefs struct {
	BriefTime      string `json:"briefTime"`
	NudgeTime      string `json:"nudgeTime"`
	HideContent    bool   `json:"hideContent"`
	DueNotify      bool   `json:"dueNotify"`
	DefaultModelID int64  `json:"defaultModelId"`
	// WhatsApp: nomor tujuan (bisa lebih dari satu), jam pesan rutin pagi & malam, pengingat ikut dikirim.
	WANumbers     []string `json:"waNumbers"`
	WAMorningTime string   `json:"waMorningTime"`
	WAEveningTime string   `json:"waEveningTime"`
	WAReminders   bool     `json:"waReminders"`
	// WAGroups: grup WhatsApp tujuan (ID …@g.us + nama). Pesan ke grup terbaca semua anggotanya, jadi isi todo
	// disembunyikan kecuali WAGroupContent dinyalakan pengguna.
	WAGroups       []WAGroup `json:"waGroups"`
	WAGroupContent bool      `json:"waGroupContent"`
	// Meegle: pengguna mengizinkan AI (lewat MCP) mengimpor work item Meegle menjadi todo.
	Meegle bool `json:"meegle"`
	// Sinkron otomatis terakhir (dari aplikasi Mac lewat meegle-cli); tidak bisa diubah lewat PUT /me/prefs.
	MeegleLastSync    string `json:"meegleLastSync"`
	MeegleLastSummary string `json:"meegleLastSummary"`
	// Format judul todo Meegle: bagian yang tampil & urutannya (diatur di web, Mac, Android).
	MeegleTitle core.TitleFormat `json:"meegleTitle"`
	// Format blok info Meegle di detail todo: baris yang tampil & urutannya.
	MeegleInfo core.InfoFormat `json:"meegleInfo"`
	// MeegleSyncRequest: waktu terakhir sinkron diminta dari perangkat lain (hanya baca).
	MeegleSyncRequest string `json:"meegleSyncRequest"`
}

// WAGroup: satu grup WhatsApp tujuan pengguna.
type WAGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// WAGroupIDs: ID grup tujuan pengguna.
func (p UserPrefs) WAGroupIDs() []string {
	out := []string{}
	for _, g := range p.WAGroups {
		out = append(out, g.ID)
	}
	return out
}

func PrefsFrom(m map[string]string) UserPrefs {
	p := UserPrefs{BriefTime: DefaultBriefTime, NudgeTime: DefaultNudgeTime, DueNotify: true,
		WANumbers: []string{}, WAMorningTime: DefaultWAMorningTime, WAEveningTime: DefaultWAEveningTime, WAReminders: true, WAGroups: []WAGroup{}}
	if v, ok := m[KeyWAMorningTime]; ok {
		p.WAMorningTime = v
	}
	if v, ok := m[KeyWAEveningTime]; ok {
		p.WAEveningTime = v
	}
	p.WAReminders = m[KeyWAReminders] != "0"
	for _, n := range strings.Split(m[KeyWANumbers], ",") {
		if n = strings.TrimSpace(n); n != "" {
			p.WANumbers = append(p.WANumbers, n)
		}
	}
	if v := m[KeyWAGroups]; v != "" {
		var list []WAGroup
		if json.Unmarshal([]byte(v), &list) == nil {
			for _, g := range list {
				if g.ID != "" {
					p.WAGroups = append(p.WAGroups, g)
				}
			}
		}
	}
	p.WAGroupContent = m[KeyWAGroupContent] == "1"
	if v, ok := m[KeyBriefTime]; ok {
		p.BriefTime = v
	}
	if v, ok := m[KeyNudgeTime]; ok {
		p.NudgeTime = v
	}
	p.HideContent = m[KeyHideContent] == "1"
	p.DueNotify = m[KeyDueNotify] != "0"
	p.Meegle = m[KeyMeegle] == "1"
	p.MeegleLastSync, p.MeegleLastSummary = m[KeyMeegleLastSync], m[KeyMeegleLastSummary]
	p.MeegleTitle = core.ParseTitleFormat(m[KeyMeegleTitle])
	p.MeegleInfo = core.ParseInfoFormat(m[KeyMeegleInfo])
	p.MeegleSyncRequest = m[KeyMeegleSyncRequest]
	if v := strings.TrimSpace(m[KeyDefaultModelID]); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil && id > 0 {
			p.DefaultModelID = id
		}
	}
	return p
}

type Scheduler struct {
	DB   *db.DB
	Push *push.Service
	// Loc mengembalikan zona waktu pengguna.
	Loc func(u db.User) *time.Location
	// OnChange dipanggil saat data pengguna berubah (next_fire_at maju).
	OnChange func(userID int64)
	// WA: notifikasi WhatsApp (WAHA). nil = mati.
	WA WhatsApp
	// PublicURL: alamat publik server untuk tautan di pesan WhatsApp (PUBLIC_URL).
	PublicURL string
}

// WhatsApp: pengirim pesan WhatsApp (whatsapp.Client; diganti tiruan di tes).
type WhatsApp interface {
	Allowed(username string) bool
	// GroupsEnabled: admin tidak mematikan grup tujuan.
	GroupsEnabled() bool
	// Queue: kirim lewat antrean; userID & kind ("morning" | "evening" | "reminder") untuk log pesan admin.
	Queue(userID int64, kind string, to []string, text string)
}

func (s *Scheduler) Run(ctx context.Context) {
	t := time.NewTicker(tick)
	defer t.Stop()
	s.runOnce(time.Now())
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.runOnce(now)
		}
	}
}

func (s *Scheduler) runOnce(now time.Time) {
	users, err := s.DB.ListUsers()
	if err != nil {
		log.Printf("scheduler: list users: %v", err)
		return
	}
	byID := map[int64]db.User{}
	for _, u := range users {
		if !u.Disabled {
			byID[u.ID] = u
		}
	}
	prefs := map[int64]UserPrefs{}
	prefsOf := func(id int64) UserPrefs {
		if p, ok := prefs[id]; ok {
			return p
		}
		m, _ := s.DB.GetUserSettings(id)
		p := PrefsFrom(m)
		prefs[id] = p
		return p
	}
	s.fireReminders(now, byID, prefsOf)
	s.dueTodos(now, byID, prefsOf)
	for _, u := range byID {
		s.daily(now, u, prefsOf(u.ID))
	}
}

func (s *Scheduler) notify(userID int64, p UserPrefs, n push.Notification) {
	if p.HideContent {
		n.Title, n.Body = "Pengingat", "Buka AI Todo untuk melihatnya"
		n.Text = ""
	}
	if _, err := s.Push.SendToUser(userID, n); err != nil && !strings.Contains(err.Error(), "belum ada perangkat") {
		log.Printf("scheduler: push user %d: %v", userID, err)
	}
}

func (s *Scheduler) fireReminders(now time.Time, users map[int64]db.User, prefsOf func(int64) UserPrefs) {
	due, err := s.DB.DueReminders(db.Stamp(now))
	if err != nil {
		log.Printf("scheduler: due reminders: %v", err)
		return
	}
	for _, r := range due {
		u, ok := users[r.UserID]
		if !ok {
			continue
		}
		loc := s.Loc(u)
		sched, err := core.ParseSchedule(r.Schedule)
		if err != nil {
			continue
		}
		fireAt, err := db.ParseStamp(r.NextFireAt)
		if err != nil {
			continue
		}
		// Hitung kemunculan berikutnya dari "sekarang" supaya kemunculan yang
		// terlewat saat server mati tidak dikirim beruntun.
		after := now
		if fireAt.After(after) {
			after = fireAt
		}
		next, more := sched.Next(after, loc, r.FireCount+1)
		newNext := ""
		if more {
			newNext = db.Stamp(next)
		}
		claimed, err := s.DB.AdvanceReminder(r.ID, r.NextFireAt, newNext, more)
		if err != nil || !claimed {
			continue
		}
		if s.OnChange != nil {
			s.OnChange(r.UserID)
		}
		if now.Sub(fireAt) > maxLate {
			continue
		}
		body := core.ReminderBody(r, sched)
		if now.Sub(fireAt) > 2*time.Minute {
			body = "(terlambat) " + body
		}
		n := push.Notification{Kind: "reminder", Title: r.Title, Body: body, URL: "/pengingat", Tag: fmt.Sprintf("reminder-%d", r.ID),
			ReminderID: r.ID, Text: copyText(r.Title, r.Message)}
		if r.TodoID != nil {
			n.TodoID = *r.TodoID
			n.URL = "/todo"
			if t, err := db.GetTodo(s.DB, r.UserID, *r.TodoID); err == nil {
				n.Text = copyText(t.Title, t.Notes)
			}
		}
		p := prefsOf(r.UserID)
		s.notify(r.UserID, p, n)
		s.waReminder(u, p, r, n, body)
	}
}

func (s *Scheduler) dueTodos(now time.Time, users map[int64]db.User, prefsOf func(int64) UserPrefs) {
	// Rentang tanggal lebar supaya semua zona waktu tercakup.
	from := now.AddDate(0, 0, -1).Format("2006-01-02")
	to := now.AddDate(0, 0, 2).Format("2006-01-02")
	todos, err := s.DB.DueTodosToNotify(from, to)
	if err != nil {
		log.Printf("scheduler: due todos: %v", err)
		return
	}
	for _, t := range todos {
		u, ok := users[t.UserID]
		if !ok {
			continue
		}
		p := prefsOf(t.UserID)
		if !p.DueNotify {
			continue
		}
		due, err := time.ParseInLocation("2006-01-02 15:04", t.DueDate+" "+t.DueTime, s.Loc(u))
		if err != nil {
			continue
		}
		if now.Before(due.Add(-dueLead)) || now.After(due.Add(maxLate)) {
			continue
		}
		claimed, err := s.DB.ClaimDueNotification(t.ID)
		if err != nil || !claimed {
			continue
		}
		mins := int(due.Sub(now).Round(time.Minute).Minutes())
		body := "Tenggat sekarang (" + t.DueTime + ")"
		if mins > 0 {
			body = fmt.Sprintf("Tenggat %d menit lagi (%s)", mins, t.DueTime)
		}
		s.notify(t.UserID, p, push.Notification{Kind: "due", Title: t.Title, Body: body, URL: "/todo", Tag: fmt.Sprintf("todo-%d", t.ID),
			TodoID: t.ID, Text: copyText(t.Title, t.Notes)})
	}
}

// daily mengirim ringkasan pagi & dorongan terlambat, sekali per hari.
func (s *Scheduler) daily(now time.Time, u db.User, p UserPrefs) {
	loc := s.Loc(u)
	local := now.In(loc)
	today := local.Format("2006-01-02")
	clock := local.Format("15:04")
	settings, _ := s.DB.GetUserSettings(u.ID)

	ready := func(at string) bool {
		if at == "" {
			return false
		}
		t, err := time.ParseInLocation("2006-01-02 15:04", today+" "+at, loc)
		// Hanya dalam 30 menit setelah jamnya, supaya restart siang tidak
		// mengirim ringkasan pagi.
		return err == nil && clock >= at && local.Sub(t) <= maxLate
	}

	if ready(p.BriefTime) && settings[keyLastBrief] != today {
		if ok, _ := s.DB.ClaimUserSetting(u.ID, keyLastBrief, settings[keyLastBrief], today); ok {
			if n, send := s.brief(u, today); send {
				s.notify(u.ID, p, n)
			}
		}
	}
	if ready(p.NudgeTime) && settings[keyLastNudge] != today {
		if ok, _ := s.DB.ClaimUserSetting(u.ID, keyLastNudge, settings[keyLastNudge], today); ok {
			if n, send := s.nudge(u, today); send {
				s.notify(u.ID, p, n)
			}
		}
	}
	if !s.waOn(u, p) {
		return
	}
	if ready(p.WAMorningTime) && settings[keyLastWAMorning] != today {
		if ok, _ := s.DB.ClaimUserSetting(u.ID, keyLastWAMorning, settings[keyLastWAMorning], today); ok {
			s.waSend(u, p, "morning", func(hide bool) (string, bool) { return s.waMorning(u, hide, local) })
		}
	}
	if ready(p.WAEveningTime) && settings[keyLastWAEvening] != today {
		if ok, _ := s.DB.ClaimUserSetting(u.ID, keyLastWAEvening, settings[keyLastWAEvening], today); ok {
			s.waSend(u, p, "evening", func(hide bool) (string, bool) { return s.waEvening(u, hide, local) })
		}
	}
}

func (s *Scheduler) openTodos(u db.User) []db.Todo {
	ts, err := db.ListTodos(s.DB, u.ID, db.TodoFilter{Status: core.StatusOpen})
	if err != nil {
		return nil
	}
	return ts
}

// copyText: teks tombol "Salin" di notifikasi — sama dengan salin todo di aplikasi
// ("Judul" + baris kosong + detail).
func copyText(title, detail string) string {
	if strings.TrimSpace(detail) == "" {
		return title
	}
	return title + "\n\n" + strings.TrimSpace(detail)
}

func titles(ts []db.Todo, n int) string {
	var out []string
	for i, t := range ts {
		if i == n {
			out = append(out, fmt.Sprintf("+%d lagi", len(ts)-n))
			break
		}
		out = append(out, t.Title)
	}
	return strings.Join(out, ", ")
}

func (s *Scheduler) brief(u db.User, today string) (push.Notification, bool) {
	var todayList, late []db.Todo
	for _, t := range s.openTodos(u) {
		switch {
		case t.DueDate == today:
			todayList = append(todayList, t)
		case t.DueDate != "" && t.DueDate < today:
			late = append(late, t)
		}
	}
	if len(todayList) == 0 && len(late) == 0 {
		return push.Notification{}, false
	}
	title := fmt.Sprintf("%d todo hari ini", len(todayList))
	if len(late) > 0 {
		title += fmt.Sprintf(", %d terlambat", len(late))
	}
	return push.Notification{Kind: "brief", Title: title, Body: titles(append(todayList, late...), 3), URL: "/todo", Tag: "brief-" + today}, true
}

func (s *Scheduler) nudge(u db.User, today string) (push.Notification, bool) {
	var late []db.Todo
	for _, t := range s.openTodos(u) {
		if t.DueDate != "" && t.DueDate < today {
			late = append(late, t)
		}
	}
	if len(late) == 0 {
		return push.Notification{}, false
	}
	return push.Notification{Kind: "nudge", Title: fmt.Sprintf("%d todo lewat tenggat", len(late)), Body: titles(late, 3), URL: "/todo",
		Tag: "nudge-" + today}, true
}
