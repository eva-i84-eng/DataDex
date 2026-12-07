package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchCharactersDecodesAPIFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"name":"Aether","elementText":"Aucun","weaponText":"Épée à une main","rarity":5,"images":{"filename_icon":"UI_AvatarIcon_PlayerBoy"}}]`))
	}))
	defer server.Close()

	characters, err := fetchCharacters(server.Client(), server.URL)
	if err != nil {
		t.Fatalf("fetchCharacters() error = %v", err)
	}
	if len(characters) != 1 {
		t.Fatalf("fetchCharacters() returned %d characters, want 1", len(characters))
	}
	if characters[0].Name != "Aether" || characters[0].Images.FilenameIcon != "UI_AvatarIcon_PlayerBoy" {
		t.Fatalf("decoded character = %#v", characters[0])
	}
}

func TestFetchCharactersRejectsNonSuccessStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, err := fetchCharacters(server.Client(), server.URL); err == nil {
		t.Fatal("fetchCharacters() error = nil, want non-success status error")
	}
}
