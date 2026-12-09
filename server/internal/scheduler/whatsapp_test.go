package scheduler

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aitodo/server/internal/db"
	"aitodo/server/internal/push"
)

type fakeWA struct {
	mu     sync.Mutex
	deny   bool
	groups map[string]bool // grup yang dibuka admin
	sent   []string
	to     [][]string
}

func (f *fakeWA) Allowed(username string) bool { return !f.deny }
func (f *fakeWA) GroupAllowed(id string) bool  { return f.groups[id] }
func (f *fakeWA) Queue(userID int64, kind string, to []string, text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.to = append(f.to, to)
	f.sent = append(f.sent, text)
}
func (f *fakeWA) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

var jkt, _ = time.LoadLocation("Asia/Jakarta")

func setupWA(t *testing.T) (*Scheduler, *fakeWA, db.User) {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	p, err := push.New(d, "mailto:test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, err := d.CreateUser(db.User{Username: "budi", PasswordHash: "x", Role: db.RoleUser})
	if err != nil {
		t.Fatal(err)
	}
	wa := &fakeWA{}
	s := &Scheduler{DB: d, Push: p, Loc: func(db.User) *time.Location { return jkt }, WA: wa, PublicURL: "https://todo.test/"}
	return s, wa, u
}

func addTodo(t *testing.T, s *Scheduler, u db.User, title, list, due, at, status, completed string) {
	t.Helper()
	if _, err := db.InsertTodo(s.DB, db.Todo{UserID: u.ID, Title: title, List: list, DueDate: due, DueTime: at, Status: status,
		Priority: "normal", Source: "manual", CompletedAt: completed}); err != nil {
		t.Fatal(err)
	}
}

func TestWhatsAppRoutine(t *testing.T) {
	s, wa, u := setupWA(t)
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, jkt)
	today, yesterday, later := day.Format("2006-01-02"), day.AddDate(0, 0, -1).Format("2006-01-02"), day.AddDate(0, 0, 5).Format("2006-01-02")
	addTodo(t, s, u, "Kirim laporan", "Kantor", yesterday, "", "open", "")
	addTodo(t, s, u, "Bayar listrik", "Rumah", today, "14:00", "open", "")
	addTodo(t, s, u, "Rapat klien", "kantor", later, "", "open", "")
	addTodo(t, s, u, "Beli galon", "", "", "", "open", "")
	addTodo(t, s, u, "Servis motor", "Rumah", today, "", "done", db.Stamp(day.Add(15*time.Hour)))

	// Tanpa nomor tujuan: tidak ada yang dikirim.
	s.runOnce(day.Add(9*time.Hour + 5*time.Minute))
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("tanpa nomor: %q", got)
	}
	s.DB.SetUserSetting(u.ID, KeyWANumbers, "6281234567890,6285711112222")
	s.DB.SetUserSetting(u.ID, keyLastWAMorning, "") // pagi ini sudah diklaim di putaran tanpa nomor

	s.runOnce(day.Add(9*time.Hour + 6*time.Minute))
	got := wa.take()
	if len(got) != 1 || len(wa.to[len(wa.to)-1]) != 2 {
		t.Fatalf("pagi: %q", got)
	}
	m := got[0]
	for _, want := range []string{"4 todo belum selesai (1 terlambat)", "*Kantor*\n• Kirim laporan _(terlambat)_\n• Rapat klien · 6 Des\n",
		"*Rumah*\n• Bayar listrik · hari ini 14.00", "*Tanpa kategori*\n• Beli galon", "👉 https://todo.test/todo"} {
		if !strings.Contains(m, want) {
			t.Errorf("pagi tanpa %q:\n%s", want, m)
		}
	}
	if strings.Index(m, "*Kantor*") > strings.Index(m, "*Tanpa kategori*") || strings.Contains(m, "Servis motor") {
		t.Errorf("urutan / isi pagi:\n%s", m)
	}
	// Sekali per hari.
	s.runOnce(day.Add(9*time.Hour + 20*time.Minute))
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("pagi terkirim dua kali: %q", got)
	}

	s.runOnce(day.Add(21*time.Hour + 1*time.Minute))
	got = wa.take()
	if len(got) != 1 {
		t.Fatalf("malam: %q", got)
	}
	for _, want := range []string{"*Review hari ini*", "✅ 1 selesai · ⏳ 4 belum selesai · ⚠️ 2 lewat/hari ini", "Selesai: Servis motor",
		"Belum selesai:\n\n*Kantor*", "👉 https://todo.test/todo"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("malam tanpa %q:\n%s", want, got[0])
		}
	}

	// Jam rutin dimatikan pengguna.
	s.DB.SetUserSetting(u.ID, KeyWAMorningTime, "")
	s.DB.SetUserSetting(u.ID, keyLastWAMorning, "")
	s.runOnce(day.AddDate(0, 0, 1).Add(9*time.Hour + 1*time.Minute))
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("pagi dimatikan: %q", got)
	}
}

func TestWhatsAppReminder(t *testing.T) {
	s, wa, u := setupWA(t)
	s.DB.SetUserSetting(u.ID, KeyWANumbers, "6281234567890")
	now := time.Now()
	sched, _ := json.Marshal(map[string]string{"kind": "once", "at": now.In(jkt).Add(-time.Minute).Format("2006-01-02T15:04")})
	add := func(title string) {
		if _, err := db.InsertReminder(s.DB, db.Reminder{UserID: u.ID, Title: title, Message: "token PLN", Schedule: sched,
			NextFireAt: db.Stamp(now.Add(-time.Minute)), Active: true}); err != nil {
			t.Fatal(err)
		}
	}
	add("Bayar listrik")
	s.runOnce(now)
	got := wa.take()
	if len(got) != 1 || !strings.HasPrefix(got[0], "🔔 *Bayar listrik*\ntoken PLN") || !strings.HasSuffix(got[0], "👉 https://todo.test/pengingat") {
		t.Fatalf("pengingat: %q", got)
	}

	s.DB.SetUserSetting(u.ID, KeyWAReminders, "0")
	add("Minum obat")
	s.runOnce(now)
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("pengingat WA dimatikan: %q", got)
	}

	s.DB.SetUserSetting(u.ID, KeyWAReminders, "1")
	s.DB.SetUserSetting(u.ID, KeyHideContent, "1")
	add("Rahasia")
	s.runOnce(now)
	if got := wa.take(); len(got) != 1 || strings.Contains(got[0], "Rahasia") {
		t.Fatalf("sembunyikan isi: %q", got)
	}

	wa.deny = true // WAHA_USERS tidak memuat pengguna ini
	s.DB.SetUserSetting(u.ID, KeyHideContent, "0")
	add("Tidak boleh")
	s.runOnce(now)
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("pengguna tidak diizinkan: %q", got)
	}
}

func TestWhatsAppGroups(t *testing.T) {
	s, wa, u := setupWA(t)
	const grp, closed = "120363000000000001@g.us", "120363000000000002@g.us"
	wa.groups = map[string]bool{grp: true}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, jkt)
	addTodo(t, s, u, "Rapat rahasia", "Kantor", day.Format("2006-01-02"), "", "open", "")

	// Hanya grup (tanpa nomor): tetap terkirim, isi todo disembunyikan secara bawaan; grup yang ditutup admin dilewati.
	s.DB.SetUserSetting(u.ID, KeyWAGroups, grp+","+closed)
	s.runOnce(day.Add(9*time.Hour + 1*time.Minute))
	got := wa.take()
	if len(got) != 1 || len(wa.to[0]) != 1 || wa.to[0][0] != grp || strings.Contains(got[0], "Rapat rahasia") ||
		!strings.Contains(got[0], "1 todo belum selesai") {
		t.Fatalf("grup (isi disembunyikan): %q → %v", got, wa.to)
	}

	// Nomor + grup: nomor dapat isi lengkap, grup hanya jumlah → dua pesan.
	wa.to = nil
	s.DB.SetUserSetting(u.ID, KeyWANumbers, "6281234567890")
	s.runOnce(day.Add(21*time.Hour + 1*time.Minute))
	got = wa.take()
	if len(got) != 2 || wa.to[0][0] != "6281234567890" || !strings.Contains(got[0], "Rapat rahasia") ||
		wa.to[1][0] != grp || strings.Contains(got[1], "Rapat rahasia") {
		t.Fatalf("nomor + grup: %q → %v", got, wa.to)
	}

	// Pengguna mengizinkan isi tampil di grup → satu pesan ke semua tujuan.
	wa.to = nil
	s.DB.SetUserSetting(u.ID, KeyWAGroupContent, "1")
	next := day.AddDate(0, 0, 1)
	s.runOnce(next.Add(9*time.Hour + 1*time.Minute))
	got = wa.take()
	if len(got) != 1 || len(wa.to[0]) != 2 || !strings.Contains(got[0], "Rapat rahasia") {
		t.Fatalf("isi di grup: %q → %v", got, wa.to)
	}

	// "Sembunyikan isi" tetap menang untuk semua tujuan.
	wa.to = nil
	s.DB.SetUserSetting(u.ID, KeyHideContent, "1")
	s.runOnce(next.Add(21*time.Hour + 1*time.Minute))
	got = wa.take()
	if len(got) != 1 || len(wa.to[0]) != 2 || strings.Contains(got[0], "Rapat rahasia") {
		t.Fatalf("sembunyikan isi: %q → %v", got, wa.to)
	}

	// Admin menutup grup & tanpa nomor → tidak ada yang dikirim.
	wa.groups = nil
	s.DB.SetUserSetting(u.ID, KeyWANumbers, "")
	s.runOnce(next.AddDate(0, 0, 1).Add(9*time.Hour + 1*time.Minute))
	if got := wa.take(); len(got) != 0 {
		t.Fatalf("grup ditutup admin: %q", got)
	}
}
