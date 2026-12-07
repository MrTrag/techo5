package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Ours: a player chosen before the switch existed (nothing kept in the file) is kept when replies come
// back to this device, so the switch can put it back. Found on the dining room Dot, 7 Dec 2026.
func TestReplyPlayerKeptWhenCleared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"brain":{"reply_player":"media_player.dining_room"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	Use(path)
	if Get().Brain.ReplyPlayerKept != "" {
		t.Fatal("the file already had a player kept")
	}
	if err := Set().Brain().SetReplyPlayer(""); err != nil {
		t.Fatal(err)
	}
	b := Get().Brain
	if b.ReplyPlayer != "" || b.ReplyPlayerKept != "media_player.dining_room" {
		t.Fatalf("cleared: player %q kept %q", b.ReplyPlayer, b.ReplyPlayerKept)
	}
	if err := Set().Brain().SetReplyPlayer("media_player.kitchen"); err != nil {
		t.Fatal(err)
	}
	if Get().Brain.ReplyPlayerKept != "media_player.kitchen" {
		t.Fatalf("a new player was not kept: %q", Get().Brain.ReplyPlayerKept)
	}
}
