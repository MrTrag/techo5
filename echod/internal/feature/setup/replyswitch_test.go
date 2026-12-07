package setup

import (
	"path/filepath"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// Ours: the switch moves replies to this device and back to the player it kept, and refuses on with no
// player ever chosen.
func TestReplySwitchKeepsThePlayer(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	countReconnects(t)

	switchReplies(true)
	if config.Get().Brain.ReplyPlayer != "" {
		t.Fatal("on with no player chosen moved replies somewhere")
	}
	if saveReplyPlayer("media_player.dining_room") != "" {
		t.Fatal("the player was not saved")
	}
	switchReplies(false)
	b := config.Get().Brain
	if b.ReplyPlayer != "" || b.ReplyPlayerKept != "media_player.dining_room" {
		t.Fatalf("off: player %q kept %q", b.ReplyPlayer, b.ReplyPlayerKept)
	}
	switchReplies(true)
	if config.Get().Brain.ReplyPlayer != "media_player.dining_room" {
		t.Fatalf("on did not put the kept player back: %q", config.Get().Brain.ReplyPlayer)
	}
	if !replyPlayerSwitch().Get() {
		t.Fatal("the switch does not show on")
	}
}
