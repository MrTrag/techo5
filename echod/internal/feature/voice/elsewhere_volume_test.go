package voice

import "testing"

// Ours (jarvis branch): a reply volume goes with the announce, and 0 leaves the player's own.
func TestPlayMediaDataVolume(t *testing.T) {
	d := playMediaData("media_player.dining_room", "http://x/a.wav", 0)
	if _, ok := d["extra"]; ok {
		t.Fatalf("volume 0 sent an extra: %v", d)
	}
	if d["announce"] != true || d["entity_id"] != "media_player.dining_room" {
		t.Fatalf("wrong call: %v", d)
	}
	d = playMediaData("media_player.dining_room", "http://x/a.wav", 35)
	ex, ok := d["extra"].(map[string]any)
	if !ok || ex["volume"] != 35 {
		t.Fatalf("volume 35 not sent: %v", d)
	}
}
