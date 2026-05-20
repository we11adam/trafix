package qbt

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestClientCallsQbittorrentAPI(t *testing.T) {
	var editForm url.Values

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/auth/login":
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if r.Form.Get("username") != "admin" || r.Form.Get("password") != "adminadmin" {
				http.Error(w, "bad credentials", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "test", Path: "/"})
			_, _ = w.Write([]byte("Ok."))
		case "/api/v2/torrents/info":
			requireSID(t, r)
			_ = json.NewEncoder(w).Encode([]Torrent{{Hash: "hash", Name: "torrent"}})
		case "/api/v2/torrents/trackers":
			requireSID(t, r)
			if got := r.URL.Query().Get("hash"); got != "hash" {
				t.Fatalf("unexpected hash query: %s", got)
			}
			_ = json.NewEncoder(w).Encode([]Tracker{{URL: "https://old.example/announce"}})
		case "/api/v2/torrents/editTracker":
			requireSID(t, r)
			if err := r.ParseForm(); err != nil {
				t.Fatal(err)
			}
			editForm = r.Form
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "admin", "adminadmin", time.Second)
	if err != nil {
		t.Fatal(err)
	}

	if err := client.Login(context.Background()); err != nil {
		t.Fatal(err)
	}
	torrents, err := client.Torrents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(torrents) != 1 || torrents[0].Hash != "hash" {
		t.Fatalf("unexpected torrents: %+v", torrents)
	}
	trackers, err := client.Trackers(context.Background(), "hash")
	if err != nil {
		t.Fatal(err)
	}
	if len(trackers) != 1 || trackers[0].URL != "https://old.example/announce" {
		t.Fatalf("unexpected trackers: %+v", trackers)
	}
	if err := client.EditTracker(context.Background(), "hash", "https://old.example/announce", "https://new.example/announce"); err != nil {
		t.Fatal(err)
	}
	if editForm.Get("hash") != "hash" || editForm.Get("origUrl") != "https://old.example/announce" || editForm.Get("newUrl") != "https://new.example/announce" {
		t.Fatalf("unexpected edit form: %+v", editForm)
	}
}

func requireSID(t *testing.T, r *http.Request) {
	t.Helper()
	cookie, err := r.Cookie("SID")
	if err != nil {
		t.Fatal(err)
	}
	if cookie.Value != "test" {
		t.Fatalf("unexpected SID cookie: %s", cookie.Value)
	}
}
