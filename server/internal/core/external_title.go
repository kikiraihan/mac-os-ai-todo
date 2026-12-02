package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"aitodo/server/internal/db"
)

// Format judul todo hasil impor (saat ini Meegle): bagian apa saja yang tampil di depan nama item dan
// urutannya, diatur pengguna (web, Mac, Android → PUT /api/me/prefs "meegleTitle"). Bagian-bagian terakhir
// dari layanan luar disimpan per link (external_links.parts) supaya judul bisa disusun ulang langsung saat
// format diubah, tanpa menunggu sinkron berikutnya.

// Bagian judul yang bisa dipilih.
const (
	TitlePriority = "priority"
	TitleState    = "state"
	TitleOwner    = "owner"
	TitleID       = "id"
	TitleType     = "type"
	TitleProject  = "project"

	OwnerFull     = "full"
	OwnerFirst    = "first"
	OwnerLast     = "last"     // nama belakang saja
	OwnerInitials = "initials" // inisial, mis. "Mohammad Zulkifli Katili" → "MZK"
)

// ValidOwnerFormat: format nama owner yang dikenal (kosong = lengkap).
func ValidOwnerFormat(o string) bool {
	switch o {
	case "", OwnerFull, OwnerFirst, OwnerLast, OwnerInitials:
		return true
	}
	return false
}

// OwnerName menulis nama owner sesuai format: lengkap, nama depan, nama belakang, atau inisial.
func OwnerName(n, format string) string {
	fs := strings.Fields(n)
	if len(fs) == 0 {
		return ""
	}
	switch format {
	case OwnerFirst:
		return fs[0]
	case OwnerLast:
		return fs[len(fs)-1]
	case OwnerInitials:
		var b strings.Builder
		for _, f := range fs {
			for _, r := range f {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					b.WriteRune(unicode.ToUpper(r))
					break
				}
			}
		}
		if b.Len() > 0 {
			return b.String()
		}
	}
	return strings.Join(fs, " ")
}

// titlePartOrder: urutan bawaan; tiga yang pertama tampil bawaan (format lama "[priority][state][owner] nama").
var titlePartOrder = []string{TitlePriority, TitleState, TitleOwner, TitleID, TitleType, TitleProject}

type TitlePart struct {
	Part string `json:"part"`
	Show bool   `json:"show"`
}

type TitleFormat struct {
	Parts []TitlePart `json:"parts"`
	// Owner: "full" (nama lengkap), "first" (nama depan saja), "last" (nama belakang saja) atau "initials" (MZK).
	Owner string `json:"owner"`
	// HideSelf: owner yang adalah pengguna sendiri tidak ditulis di judul.
	HideSelf bool `json:"hideSelf"`
}

func DefaultTitleFormat() TitleFormat {
	f := TitleFormat{Owner: OwnerFull}
	for i, p := range titlePartOrder {
		f.Parts = append(f.Parts, TitlePart{Part: p, Show: i < 3})
	}
	return f
}

// Normalize: bagian tidak dikenal / ganda dibuang, yang belum ada ditambahkan di akhir (tersembunyi);
// tanpa bagian sama sekali = urutan & pilihan bawaan.
func (f TitleFormat) Normalize() TitleFormat {
	out := TitleFormat{Owner: f.Owner, HideSelf: f.HideSelf}
	if out.Owner == "" || !ValidOwnerFormat(out.Owner) {
		out.Owner = OwnerFull
	}
	out.Parts = normalizeParts(f.Parts, titlePartOrder, DefaultTitleFormat().Parts)
	return out
}

// normalizeParts: bagian tidak dikenal / ganda dibuang, yang belum ada ditambahkan di akhir (tersembunyi);
// tanpa bagian yang dikenal sama sekali = def.
func normalizeParts(parts []TitlePart, order []string, def []TitlePart) []TitlePart {
	var out []TitlePart
	seen := map[string]bool{}
	known := map[string]bool{}
	for _, p := range order {
		known[p] = true
	}
	for _, p := range parts {
		if known[p.Part] && !seen[p.Part] {
			seen[p.Part] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return append([]TitlePart(nil), def...)
	}
	for _, p := range order {
		if !seen[p] {
			out = append(out, TitlePart{Part: p})
		}
	}
	return out
}

// ParseTitleFormat membaca setting tersimpan (JSON); kosong / rusak = bawaan.
func ParseTitleFormat(s string) TitleFormat {
	if strings.TrimSpace(s) == "" {
		return DefaultTitleFormat()
	}
	var f TitleFormat
	if json.Unmarshal([]byte(s), &f) != nil || len(f.Parts) == 0 {
		return DefaultTitleFormat()
	}
	return f.Normalize()
}

func (f TitleFormat) String() string {
	b, _ := json.Marshal(f.Normalize())
	return string(b)
}

// ExternalPerson: orang di layanan luar (nama + user_key, key untuk mengenali "saya sendiri").
type ExternalPerson struct {
	Name string `json:"name"`
	Key  string `json:"key,omitempty"`
}

// ExternalParts: data terakhir dari layanan luar untuk menyusun judul & blok info.
type ExternalParts struct {
	Name     string           `json:"name"`
	Priority string           `json:"priority,omitempty"`
	State    string           `json:"state,omitempty"`
	Owners   []ExternalPerson `json:"owners,omitempty"`
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Project  string           `json:"project,omitempty"`
	// URL: tautan item; Due: tenggat "YYYY-MM-DD" (zona pengguna); Created: waktu dibuat (RFC3339 UTC).
	URL     string `json:"url,omitempty"`
	Due     string `json:"due,omitempty"`
	Created string `json:"created,omitempty"`
}

// RenderTitle: "[bagian][bagian] nama" sesuai format (bagian kosong dilewati), maks. MaxTitle karakter.
// self = pengguna sendiri di layanan luar (untuk HideSelf; boleh kosong).
func RenderTitle(p ExternalParts, f TitleFormat, self ExternalPerson) string {
	var b strings.Builder
	for _, tp := range f.Normalize().Parts {
		if !tp.Show {
			continue
		}
		var v string
		switch tp.Part {
		case TitlePriority:
			v = strings.ToLower(p.Priority)
		case TitleState:
			v = p.State
		case TitleOwner:
			var names []string
			for _, o := range p.Owners {
				if f.HideSelf && isSelf(o, self) {
					continue
				}
				n := OwnerName(o.Name, f.Owner)
				if n != "" && !containsStr(names, n) {
					names = append(names, n)
				}
			}
			v = strings.Join(names, ", ")
		case TitleID:
			if p.ID != "" {
				v = "#" + p.ID
			}
		case TitleType:
			v = p.Type
		case TitleProject:
			v = p.Project
		}
		if v = strings.TrimSpace(v); v != "" {
			b.WriteString("[" + v + "]")
		}
	}
	if b.Len() > 0 {
		b.WriteString(" ")
	}
	b.WriteString(strings.Join(strings.Fields(p.Name), " "))
	s := b.String()
	if utf8.RuneCountInString(s) > MaxTitle {
		r := []rune(s)
		s = string(append(r[:MaxTitle-1], '…'))
	}
	return s
}

func isSelf(o, self ExternalPerson) bool {
	if self.Key != "" && o.Key != "" {
		return o.Key == self.Key
	}
	return self.Name != "" && strings.EqualFold(strings.Join(strings.Fields(o.Name), " "), strings.Join(strings.Fields(self.Name), " "))
}

func containsStr(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Bagian blok info di detail todo (di antara "----- sync from … -----" dan "----- end sync -----").
const (
	InfoLink     = "link"
	InfoPriority = "priority"
	InfoState    = "state"
	InfoOwner    = "owner"
	InfoDue      = "due"
	InfoCreated  = "created"
	InfoOngoing  = "ongoing"
)

// infoPartOrder: urutan bawaan; semua tampil bawaan.
var infoPartOrder = []string{InfoLink, InfoPriority, InfoState, InfoOwner, InfoDue, InfoCreated, InfoOngoing}

// InfoFormat: baris apa saja yang ditulis di blok info & urutannya (pref "meegleInfo").
type InfoFormat struct {
	Parts []TitlePart `json:"parts"`
}

func DefaultInfoFormat() InfoFormat {
	var f InfoFormat
	for _, p := range infoPartOrder {
		f.Parts = append(f.Parts, TitlePart{Part: p, Show: true})
	}
	return f
}

func (f InfoFormat) Normalize() InfoFormat {
	return InfoFormat{Parts: normalizeParts(f.Parts, infoPartOrder, DefaultInfoFormat().Parts)}
}

// ParseInfoFormat membaca setting tersimpan (JSON); kosong / rusak = bawaan.
func ParseInfoFormat(s string) InfoFormat {
	var f InfoFormat
	if strings.TrimSpace(s) == "" || json.Unmarshal([]byte(s), &f) != nil || len(f.Parts) == 0 {
		return DefaultInfoFormat()
	}
	return f.Normalize()
}

func (f InfoFormat) String() string {
	b, _ := json.Marshal(f.Normalize())
	return string(b)
}

// RenderInfo menyusun blok info sesuai format, mis.
//
//	https://…/detail/123
//	priority: p0
//	state: development
//	node owner: Kiki
//	due: 2026-06-01
//	created: 2026-05-13
//	on going: 1 bulan 2 hari
//
// Baris yang datanya kosong dilewati. now & loc: untuk tanggal dibuat (zona pengguna) dan lama berjalan.
func RenderInfo(p ExternalParts, f InfoFormat, now time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}
	created, hasCreated := time.Time{}, false
	if p.Created != "" {
		if t, err := time.Parse(time.RFC3339, p.Created); err == nil {
			created, hasCreated = t.In(loc), true
		}
	}
	var lines []string
	for _, tp := range f.Normalize().Parts {
		if !tp.Show {
			continue
		}
		var v string
		switch tp.Part {
		case InfoLink:
			v = p.URL
		case InfoPriority:
			if p.Priority != "" {
				v = "priority: " + strings.ToLower(p.Priority)
			}
		case InfoState:
			if p.State != "" {
				v = "state: " + p.State
			}
		case InfoOwner:
			var names []string
			for _, o := range p.Owners {
				if n := OwnerName(o.Name, OwnerFull); n != "" && !containsStr(names, n) {
					names = append(names, n)
				}
			}
			if len(names) > 0 {
				v = "node owner: " + strings.Join(names, ", ")
			}
		case InfoDue:
			if p.Due != "" {
				v = "due: " + p.Due
			}
		case InfoCreated:
			if hasCreated {
				v = "created: " + created.Format("2006-01-02")
			}
		case InfoOngoing:
			if hasCreated {
				v = "on going: " + Elapsed(created, now.In(loc))
			}
		}
		if v != "" {
			lines = append(lines, v)
		}
	}
	return strings.Join(lines, "\n")
}

// Elapsed: lama dari a sampai b dalam hari kalender, mis. "1 tahun 2 bulan 3 hari", "5 hari", "kurang dari 1 hari".
func Elapsed(a, b time.Time) string {
	a = time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	b = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	if !b.After(a) {
		return "kurang dari 1 hari"
	}
	months := (b.Year()-a.Year())*12 + int(b.Month()-a.Month())
	if addMonths(a, months).After(b) {
		months--
	}
	days := int(b.Sub(addMonths(a, months)).Hours() / 24)
	var parts []string
	if y := months / 12; y > 0 {
		parts = append(parts, fmt.Sprintf("%d tahun", y))
	}
	if m := months % 12; m > 0 {
		parts = append(parts, fmt.Sprintf("%d bulan", m))
	}
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%d hari", days))
	}
	return strings.Join(parts, " ")
}

// addMonths: tambah n bulan, tanggal dipotong ke akhir bulan (31 Jan + 1 bulan = 28/29 Feb, bukan 3 Mar).
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return time.Date(first.Year(), first.Month(), min(t.Day(), last), 0, 0, 0, 0, time.UTC)
}

// RerenderExternal menyusun ulang judul & blok info semua todo impor pengguna (yang punya bagian tersimpan)
// dengan format baru; hanya todo yang berubah yang ditulis (lewat UpdateTodo, validasi sama). Catatan pengguna
// di luar blok info tidak disentuh (withInfo). Mengembalikan jumlah todo yang berubah.
func RerenderExternal(c *Ctx, provider string, tf TitleFormat, inf InfoFormat, self ExternalPerson, now time.Time) (int, error) {
	links, err := db.ListExternalLinks(c.Q, c.UserID, provider)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, l := range links {
		if l.Parts == "" {
			continue
		}
		var p ExternalParts
		if json.Unmarshal([]byte(l.Parts), &p) != nil || p.Name == "" {
			continue
		}
		t, err := db.GetTodo(c.Q, c.UserID, l.TodoID)
		if err != nil {
			continue // todo sudah dihapus
		}
		if p.URL == "" {
			p.URL = l.URL
		}
		in := TodoInput{}
		if title := RenderTitle(p, tf, self); title != t.Title {
			in.Title = &title
		}
		info := clean(RenderInfo(p, inf, now, c.Loc))
		if notes := withInfo(t.Notes, l.InfoBlock, info, syncMarker(provider), SyncEndMarker); notes != t.Notes {
			in.Notes = &notes
		}
		if in.Title == nil && in.Notes == nil {
			continue
		}
		if _, err := UpdateTodo(c, t.ID, in); err != nil {
			return n, err
		}
		if l.InfoBlock != info {
			l.InfoBlock = info
			if err := db.UpdateExternalLink(c.Q, l); err != nil {
				return n, err
			}
		}
		n++
	}
	return n, nil
}
