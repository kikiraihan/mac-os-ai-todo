package core

import (
	"encoding/json"
	"strings"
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

	OwnerFull  = "full"
	OwnerFirst = "first"
)

// titlePartOrder: urutan bawaan; tiga yang pertama tampil bawaan (format lama "[priority][state][owner] nama").
var titlePartOrder = []string{TitlePriority, TitleState, TitleOwner, TitleID, TitleType, TitleProject}

type TitlePart struct {
	Part string `json:"part"`
	Show bool   `json:"show"`
}

type TitleFormat struct {
	Parts []TitlePart `json:"parts"`
	// Owner: "full" (nama lengkap) atau "first" (nama depan saja).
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
	if out.Owner != OwnerFirst {
		out.Owner = OwnerFull
	}
	seen := map[string]bool{}
	known := map[string]bool{}
	for _, p := range titlePartOrder {
		known[p] = true
	}
	for _, p := range f.Parts {
		if known[p.Part] && !seen[p.Part] {
			seen[p.Part] = true
			out.Parts = append(out.Parts, p)
		}
	}
	if len(out.Parts) == 0 { // tanpa bagian yang dikenal = bawaan
		out.Parts = DefaultTitleFormat().Parts
	}
	for _, p := range titlePartOrder {
		if !seen[p] && len(out.Parts) < len(titlePartOrder) {
			out.Parts = append(out.Parts, TitlePart{Part: p})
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

// ExternalParts: data terakhir dari layanan luar untuk menyusun judul.
type ExternalParts struct {
	Name     string           `json:"name"`
	Priority string           `json:"priority,omitempty"`
	State    string           `json:"state,omitempty"`
	Owners   []ExternalPerson `json:"owners,omitempty"`
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Project  string           `json:"project,omitempty"`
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
				n := o.Name
				if f.Owner == OwnerFirst {
					if fs := strings.Fields(n); len(fs) > 0 {
						n = fs[0]
					}
				}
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

// RetitleExternal menyusun ulang judul semua todo impor pengguna (yang punya bagian tersimpan) dengan format
// baru; hanya todo yang judulnya berubah yang ditulis (lewat UpdateTodo, validasi sama). Mengembalikan jumlahnya.
func RetitleExternal(c *Ctx, provider string, f TitleFormat, self ExternalPerson) (int, error) {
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
		title := RenderTitle(p, f, self)
		if title == t.Title {
			continue
		}
		if _, err := UpdateTodo(c, t.ID, TodoInput{Title: &title}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
