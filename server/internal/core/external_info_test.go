package core

import (
	"testing"
	"time"
)

func TestOwnerName(t *testing.T) {
	for f, want := range map[string]string{
		OwnerFull: "Mohammad Zulkifli Katili", OwnerFirst: "Mohammad", OwnerLast: "Katili", OwnerInitials: "MZK", "": "Mohammad Zulkifli Katili",
	} {
		if got := OwnerName("  Mohammad  Zulkifli Katili ", f); got != want {
			t.Fatalf("%s: %q", f, got)
		}
	}
	if OwnerName("kiki", OwnerInitials) != "K" || OwnerName("", OwnerFirst) != "" {
		t.Fatal("satu kata / kosong")
	}
	if ValidOwnerFormat("nickname") || !ValidOwnerFormat(OwnerInitials) {
		t.Fatal("validasi format owner")
	}
}

func TestElapsed(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse("2006-01-02", s); return v }
	for _, c := range []struct{ a, b, want string }{
		{"2026-05-13", "2026-05-13", "kurang dari 1 hari"},
		{"2026-05-13", "2026-05-20", "7 hari"},
		{"2026-05-13", "2026-06-13", "1 bulan"},
		{"2026-01-31", "2026-03-01", "1 bulan 1 hari"},
		{"2025-05-13", "2026-08-15", "1 tahun 3 bulan 2 hari"},
		{"2026-05-13", "2026-05-01", "kurang dari 1 hari"},
	} {
		if got := Elapsed(d(c.a), d(c.b)); got != c.want {
			t.Fatalf("%s→%s: %q, mau %q", c.a, c.b, got, c.want)
		}
	}
}

func TestRenderInfo(t *testing.T) {
	p := ExternalParts{Name: "Voucher", Priority: "P0", State: "Dev", Owners: []ExternalPerson{{Name: "Kiki R"}},
		URL: "https://x/detail/1", Due: "2026-06-01", Created: "2026-05-12T20:00:00Z"}
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, jkt)
	want := "https://x/detail/1\npriority: p0\nstate: Dev\nnode owner: Kiki R\ndue: 2026-06-01\ncreated: 2026-05-13\non going: 7 hari"
	if got := RenderInfo(p, DefaultInfoFormat(), now, jkt); got != want {
		t.Fatalf("bawaan:\n%s", got)
	}
	f := InfoFormat{Parts: []TitlePart{{Part: InfoOngoing, Show: true}, {Part: InfoLink, Show: true}, {Part: InfoState}, {Part: "x", Show: true}}}
	if got := RenderInfo(p, f, now, jkt); got != "on going: 7 hari\nhttps://x/detail/1" {
		t.Fatalf("format pilihan: %q", got)
	}
	if n := f.Normalize(); len(n.Parts) != 7 || n.Parts[0].Part != InfoOngoing || n.Parts[3].Show {
		t.Fatalf("normalize: %+v", n)
	}
	if got := RenderInfo(ExternalParts{Name: "x"}, DefaultInfoFormat(), now, jkt); got != "" {
		t.Fatalf("tanpa data: %q", got)
	}
	if ParseInfoFormat("rusak").String() != DefaultInfoFormat().String() {
		t.Fatal("setting rusak = bawaan")
	}
}
