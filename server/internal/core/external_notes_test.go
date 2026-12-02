package core

import "testing"

func TestWithInfo(t *testing.T) {
	const s, e = "----- sync from meegle -----", SyncEndMarker
	blk := func(b string) string { return s + "\n" + b + "\n" + e }
	for _, c := range []struct{ name, notes, old, new, want string }{
		{"baru tanpa catatan", "", "", "state: QA", blk("state: QA")},
		{"baru dengan catatan", "catatan", "", "state: QA", "catatan\n\n" + blk("state: QA")},
		{"isi di antara garis diganti, atas & bawah utuh",
			"atas\n\n" + s + "\nstate: QA\nubahan\n" + e + "\n\nbawah\nlagi", "state: QA", "state: Dev",
			"atas\n\n" + blk("state: Dev") + "\n\nbawah\nlagi"},
		{"garis harus satu baris utuh", "x " + s + " y", "", "state: QA", "x " + s + " y\n\n" + blk("state: QA")},
		{"format lama: blok di awal", "state: QA\n\ncatatan", "state: QA", "state: Dev", "catatan\n\n" + blk("state: Dev")},
		{"format sementara tanpa penutup di akhir", "catatan\n\n" + s + "\nstate: QA", "state: QA", "state: Dev",
			"catatan\n\n" + blk("state: Dev")},
		{"penutup terhapus: tidak ada yang dihapus, blok baru di bawah",
			"atas\n" + s + "\nstate: QA diubah\nbawah", "state: QA", "state: Dev",
			"atas\n" + s + "\nstate: QA diubah\nbawah\n\n" + blk("state: Dev")},
		{"pembuka terhapus: tidak ada yang dihapus", "atas\nstate: QA diubah\n" + e + "\nbawah", "state: QA", "state: Dev",
			"atas\nstate: QA diubah\n" + e + "\nbawah\n\n" + blk("state: Dev")},
		{"sesudah rusak: pasangan utuh terakhir yang dipakai, sisa lama tidak disentuh",
			"atas\n" + s + "\nsisa\nbawah\n\n" + blk("state: Dev") + "\n\nakhir", "state: Dev", "state: QA",
			"atas\n" + s + "\nsisa\nbawah\n\n" + blk("state: QA") + "\n\nakhir"},
		{"info kosong = blok & garis dibuang", "atas\n\n" + blk("state: QA") + "\n\nbawah", "state: QA", "", "atas\n\nbawah"},
		{"CRLF", "atas\r\n" + s + "\r\nstate: QA\r\n" + e + "\r\nbawah", "state: QA", "state: Dev",
			"atas\n\n" + blk("state: Dev") + "\n\nbawah"},
	} {
		if got := withInfo(c.notes, c.old, c.new, s, e); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
	if syncMarker(ProviderMeegle) != s {
		t.Fatal(syncMarker(ProviderMeegle))
	}
}
