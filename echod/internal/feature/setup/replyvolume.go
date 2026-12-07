package setup

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/voice"
)

// The volume replies play at on another player (ours, jarvis branch). It is a box in the "Replies play
// on" form; English only, so it adds nothing to the translation catalogues we would carry at a merge.

// replyVolumeField is the box, inside the reply player's form.
func replyVolumeField(w http.ResponseWriter) {
	v := ""
	if n := config.Get().Brain.ReplyVolume; n > 0 {
		v = strconv.Itoa(n)
	}
	fmt.Fprintf(w, `<label for="replyvolume">%s</label>
	 <input id="replyvolume" name="volume" type="number" min="0" max="100" value="%s" placeholder="0">
	 <p class="note">The volume, 1 to 100, replies are said at on that player, whatever its music was left at. Empty or 0 uses the player's own volume.</p>`,
		tr("web_sounds_volume"), v)
}

// saveReplyVolume keeps the volume, or says why it is not one.
func saveReplyVolume(s string) string {
	s = strings.TrimSpace(s)
	n := 0
	if s != "" {
		var err error
		if n, err = strconv.Atoi(s); err != nil {
			return "the volume is a number, 0 to 100"
		}
	}
	if err := config.Set().Brain().SetReplyVolume(n); err != nil {
		return err.Error()
	}
	slog.Info("setup page: reply volume was set", "volume", n)
	voice.ShowReplyVolume()
	return ""
}
