package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"aitodo/server/internal/db"
	"aitodo/server/internal/fcm"
)

// Kotak masuk notifikasi (aplikasi Android) dan pendaftaran token FCM.

func (s *Server) inboxRoutes() {
	m := s.Mux
	m.HandleFunc("GET /api/notifications", s.authed(s.listInbox))
	m.HandleFunc("POST /api/push/fcm", s.authed(s.fcmRegister))
	m.HandleFunc("POST /api/push/fcm/unregister", s.authed(s.fcmUnregister))
	m.HandleFunc("GET /api/app/android/config", s.authed(s.androidConfig))
}

// listInbox: notifikasi setelah ?after=<id> untuk aplikasi Android. Tanpa after =
// hanya nomor terakhir (dipakai saat baru login supaya notifikasi lama tidak muncul).
func (s *Server) listInbox(w http.ResponseWriter, r *http.Request) {
	u, sess := userOf(r), sessionOf(r)
	last, err := s.DB.LastNotificationID(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	items := []json.RawMessage{}
	if v := r.URL.Query().Get("after"); v != "" {
		after, err := strconv.ParseInt(v, 10, 64)
		if err != nil || after < 0 {
			writeErr(w, http.StatusBadRequest, "after tidak valid")
			return
		}
		rows, err := s.DB.ListNotifications(u.ID, after, 50)
		if err != nil {
			fail(w, err)
			return
		}
		for _, n := range rows {
			if n.ExceptSessionID != 0 && n.ExceptSessionID == sess.ID {
				continue
			}
			var p map[string]any
			if json.Unmarshal([]byte(n.Payload), &p) != nil {
				continue
			}
			p["id"], p["createdAt"] = n.ID, n.CreatedAt
			b, _ := json.Marshal(p)
			items = append(items, b)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"last": last, "items": items, "rev": s.Hub.Rev(u.ID)})
}

func (s *Server) fcmRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &in) {
		return
	}
	sess := sessionOf(r)
	if sess.Kind != db.SessionDevice {
		writeErr(w, http.StatusBadRequest, "token FCM hanya untuk aplikasi Android")
		return
	}
	if !fcm.ValidToken(in.Token) {
		writeErr(w, http.StatusBadRequest, "token FCM tidak valid")
		return
	}
	if err := s.DB.UpsertFCMToken(db.FCMToken{UserID: userOf(r).ID, SessionID: sess.ID, Token: in.Token}); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) fcmUnregister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.DB.DeleteFCMToken(userOf(r).ID, in.Token); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// androidConfig: pengenal Firebase (bukan rahasia; normalnya tertanam di google-services.json)
// supaya satu APK bisa dipakai dengan server mana pun. fcm = null → aplikasi memakai long-poll.
func (s *Server) androidConfig(w http.ResponseWriter, r *http.Request) {
	var cfg any
	if s.FCM.Ready() {
		cfg = s.FCM.Android
	}
	writeJSON(w, http.StatusOK, map[string]any{"fcm": cfg, "version": s.Cfg.Version})
}
