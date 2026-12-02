package core

import "testing"

func TestWithInfo(t *testing.T) {
	const m = "----- sync from meegle -----"
	for _, c := range []struct{ name, notes, old, new, want string }{
		{"baru tanpa catatan", "", "", "state: QA", m + "\nstate: QA"},
		{"baru dengan catatan", "catatan", "", "state: QA", "catatan\n\n" + m + "\nstate: QA"},
		{"bawah pemisah diganti", "atas\n\n" + m + "\nstate: QA\nubahan", "state: QA", "state: Dev", "atas\n\n" + m + "\nstate: Dev"},
		{"pemisah di tengah baris bukan pemisah", "x " + m + " y", "", "state: QA", "x " + m + " y\n\n" + m + "\nstate: QA"},
		{"format lama: blok di awal", "state: QA\n\ncatatan", "state: QA", "state: Dev", "catatan\n\n" + m + "\nstate: Dev"},
		{"pemisah dihapus pengguna, blok di akhir", "catatan\n\nstate: QA", "state: QA", "state: Dev", "catatan\n\n" + m + "\nstate: Dev"},
		{"info kosong = pemisah dibuang", "catatan\n\n" + m + "\nstate: QA", "state: QA", "", "catatan"},
	} {
		if got := withInfo(c.notes, c.old, c.new, m); got != c.want {
			t.Errorf("%s: %q, mau %q", c.name, got, c.want)
		}
	}
	if syncMarker(ProviderMeegle) != m {
		t.Fatal(syncMarker(ProviderMeegle))
	}
}
