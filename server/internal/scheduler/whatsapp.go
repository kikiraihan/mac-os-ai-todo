package scheduler

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"aitodo/server/internal/core"
	"aitodo/server/internal/db"
	"aitodo/server/internal/push"
)

// Pesan WhatsApp: singkat, todo dikelompokkan per kategori, ditutup tautan ke AI Todo.
const (
	waPerCategory = 5  // todo per kategori sebelum "+N lagi"
	waMaxItems    = 20 // total todo di satu pesan
)

var waMonths = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// waOn: WhatsApp aktif di server, pengguna diizinkan, dan punya nomor / grup tujuan.
func (s *Scheduler) waOn(u db.User, p UserPrefs) bool {
	return s.WA != nil && len(p.WANumbers)+len(s.waGroups(p)) > 0 && s.WA.Allowed(u.Username)
}

// waGroups: grup tujuan pengguna yang masih dibuka admin (grup yang ditutup admin langsung berhenti menerima).
func (s *Scheduler) waGroups(p UserPrefs) []string {
	var out []string
	for _, g := range p.WAGroups {
		if s.WA.GroupAllowed(g) {
			out = append(out, g)
		}
	}
	return out
}

// waSend mengantre satu pesan ke nomor & grup pengguna. build(hide) menyusun teksnya: nomor mengikuti
// "sembunyikan isi", grup selalu disembunyikan kecuali pengguna mengizinkan isi todo tampil di grup.
func (s *Scheduler) waSend(u db.User, p UserPrefs, kind string, build func(hide bool) (string, bool)) {
	groups := s.waGroups(p)
	groupHide := p.HideContent || !p.WAGroupContent
	if groupHide == p.HideContent {
		if text, ok := build(p.HideContent); ok {
			s.WA.Queue(u.ID, kind, append(append([]string(nil), p.WANumbers...), groups...), text)
		}
		return
	}
	if len(p.WANumbers) > 0 {
		if text, ok := build(p.HideContent); ok {
			s.WA.Queue(u.ID, kind, p.WANumbers, text)
		}
	}
	if len(groups) > 0 {
		if text, ok := build(groupHide); ok {
			s.WA.Queue(u.ID, kind, groups, text)
		}
	}
}

// link: tautan ke halaman AI Todo (web / PWA). Tanpa PUBLIC_URL tidak ada tautan.
func (s *Scheduler) link(path string) string {
	base := strings.TrimRight(strings.TrimSpace(s.PublicURL), "/")
	if base == "" {
		return ""
	}
	return "\n\n👉 " + base + path
}

func (s *Scheduler) waReminder(u db.User, p UserPrefs, r db.Reminder, n push.Notification, body string) {
	if !s.waOn(u, p) || !p.WAReminders {
		return
	}
	s.waSend(u, p, "reminder", func(hide bool) (string, bool) {
		if hide {
			return "🔔 Ada pengingat. Buka AI Todo untuk melihatnya." + s.link(n.URL), true
		}
		text := "🔔 *" + waEscape(r.Title) + "*"
		if strings.TrimSpace(body) != "" && body != r.Title {
			text += "\n" + strings.TrimSpace(body)
		}
		if n.TodoID != 0 {
			if t, err := db.GetTodo(s.DB, u.ID, n.TodoID); err == nil && t.Title != r.Title {
				text += "\nTodo: " + t.Title
			}
		}
		return text + s.link(n.URL), true
	})
}

// waMorning: pesan rutin pagi — semua todo yang belum selesai, per kategori. hide = hanya jumlah (tanpa judul).
func (s *Scheduler) waMorning(u db.User, hide bool, now time.Time) (string, bool) {
	open := sortTodos(s.openTodos(u))
	if len(open) == 0 {
		return "", false
	}
	today := now.Format("2006-01-02")
	late := 0
	for _, t := range open {
		if t.DueDate != "" && t.DueDate < today {
			late++
		}
	}
	head := fmt.Sprintf("☀️ *Pagi!* %d todo belum selesai", len(open))
	if late > 0 {
		head += fmt.Sprintf(" (%d terlambat)", late)
	}
	if hide {
		return head + "." + s.link("/todo"), true
	}
	return head + ":\n" + waGroups(open, now) + s.link("/todo"), true
}

// waEvening: pesan rutin malam — review hari ini (selesai vs belum) + daftar yang belum selesai. hide = hanya jumlah.
func (s *Scheduler) waEvening(u db.User, hide bool, now time.Time) (string, bool) {
	open := sortTodos(s.openTodos(u))
	today := now.Format("2006-01-02")
	var doneToday []db.Todo
	if done, err := db.ListTodos(s.DB, u.ID, db.TodoFilter{Status: core.StatusDone}); err == nil {
		for _, t := range done {
			if at, err := db.ParseStamp(t.CompletedAt); err == nil && at.In(now.Location()).Format("2006-01-02") == today {
				doneToday = append(doneToday, t)
			}
		}
	}
	if len(open) == 0 && len(doneToday) == 0 {
		return "", false
	}
	missed := 0 // tenggat hari ini / sebelumnya yang belum selesai
	for _, t := range open {
		if t.DueDate != "" && t.DueDate <= today {
			missed++
		}
	}
	head := fmt.Sprintf("🌙 *Review hari ini*\n✅ %d selesai · ⏳ %d belum selesai", len(doneToday), len(open))
	if missed > 0 {
		head += fmt.Sprintf(" · ⚠️ %d lewat/hari ini", missed)
	}
	if hide {
		return head + s.link("/todo"), true
	}
	var b strings.Builder
	b.WriteString(head)
	if len(doneToday) > 0 {
		names := make([]string, 0, len(doneToday))
		for _, t := range doneToday {
			names = append(names, t.Title)
		}
		b.WriteString("\n\nSelesai: " + titlesOf(names, 3))
	}
	if len(open) == 0 {
		b.WriteString("\n\nSemua beres 🎉")
	} else {
		b.WriteString("\n\nBelum selesai:\n" + waGroups(open, now))
	}
	return b.String() + s.link("/todo"), true
}

// sortTodos: tenggat terdekat dulu (tanpa tenggat paling bawah), lalu jam, lalu urutan dibuat.
func sortTodos(ts []db.Todo) []db.Todo {
	sort.SliceStable(ts, func(i, j int) bool {
		a, b := ts[i], ts[j]
		if (a.DueDate == "") != (b.DueDate == "") {
			return b.DueDate == ""
		}
		if a.DueDate != b.DueDate {
			return a.DueDate < b.DueDate
		}
		if (a.DueTime == "") != (b.DueTime == "") {
			return b.DueTime == ""
		}
		if a.DueTime != b.DueTime {
			return a.DueTime < b.DueTime
		}
		return a.ID < b.ID
	})
	return ts
}

// waGroups: daftar todo per kategori (kategori A–Z, "Tanpa kategori" paling bawah), dibatasi supaya singkat.
func waGroups(ts []db.Todo, now time.Time) string {
	// "Kantor" & "kantor" satu kelompok; nama yang tampil = ejaan pertama.
	byCat := map[string][]db.Todo{}
	label := map[string]string{}
	var cats []string
	for _, t := range ts {
		name := strings.TrimSpace(t.List)
		c := strings.ToLower(name)
		if _, ok := byCat[c]; !ok {
			cats = append(cats, c)
			label[c] = name
		}
		byCat[c] = append(byCat[c], t)
	}
	sort.SliceStable(cats, func(i, j int) bool {
		if (cats[i] == "") != (cats[j] == "") {
			return cats[j] == ""
		}
		return cats[i] < cats[j]
	})
	var b strings.Builder
	shown := 0
	for _, c := range cats {
		if shown >= waMaxItems {
			break
		}
		name := label[c]
		if name == "" {
			name = "Tanpa kategori"
		}
		b.WriteString("\n*" + waEscape(name) + "*\n")
		list := byCat[c]
		for i, t := range list {
			if i == waPerCategory || shown >= waMaxItems {
				b.WriteString(fmt.Sprintf("• +%d lagi\n", len(list)-i))
				break
			}
			b.WriteString("• " + t.Title + waDue(t, now) + "\n")
			shown++
		}
	}
	if rest := len(ts) - shown; rest > 0 && shown >= waMaxItems {
		b.WriteString(fmt.Sprintf("\n…dan %d lainnya", rest))
	}
	return strings.TrimRight(b.String(), "\n")
}

// waDue: keterangan tenggat singkat: " (terlambat)", " · hari ini 14.00", " · besok", " · 3 Des".
func waDue(t db.Todo, now time.Time) string {
	if t.DueDate == "" {
		return ""
	}
	today := now.Format("2006-01-02")
	tm := ""
	if t.DueTime != "" {
		tm = " " + strings.Replace(t.DueTime, ":", ".", 1)
	}
	switch {
	case t.DueDate < today:
		return " _(terlambat)_"
	case t.DueDate == today:
		return " · hari ini" + tm
	case t.DueDate == now.AddDate(0, 0, 1).Format("2006-01-02"):
		return " · besok" + tm
	}
	d, err := time.Parse("2006-01-02", t.DueDate)
	if err != nil {
		return ""
	}
	return fmt.Sprintf(" · %d %s%s", d.Day(), waMonths[d.Month()-1], tm)
}

func titlesOf(names []string, n int) string {
	if len(names) > n {
		return strings.Join(names[:n], ", ") + fmt.Sprintf(", +%d", len(names)-n)
	}
	return strings.Join(names, ", ")
}

// waEscape: judul/kategori di dalam *tebal* — bintang di teks akan memutus format WhatsApp.
func waEscape(s string) string { return strings.ReplaceAll(s, "*", "") }
