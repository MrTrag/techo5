package setup

import (
	"log/slog"
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// Ours (jarvis branch): a switch in Home Assistant that sends replies to the other player ("Replies play
// on", config.Brain.ReplyPlayer) or back to this device, so a room can be flipped from a dashboard or an
// automation without the setup page. Off keeps the player in config.Brain.ReplyPlayerKept; on puts it
// back. Both go through saveReplyPlayer, as the setup page's form does, so the reconnect it may need
// still follows. With no player ever chosen, on is refused and the switch stays off: the player is
// chosen once on the setup page.

var replySwitch struct {
	once sync.Once
	sw   *esphome.Switch
}

// replyPlayerSwitch is the switch, made once.
func replyPlayerSwitch() *esphome.Switch {
	replySwitch.once.Do(func() {
		sw := &esphome.Switch{
			Base: esphome.Base{
				ObjectID: "replies_on_player",
				Name:     "Replies on the other player",
				Icon:     "mdi:speaker-wireless",
				Category: esphome.CategoryConfig,
			},
		}
		sw.OnCommand = func(on bool) { switchReplies(on) }
		replySwitch.sw = sw
		showReplySwitch()
	})
	return replySwitch.sw
}

// switchReplies sends replies to the kept player (on) or to this device (off).
func switchReplies(on bool) {
	defer showReplySwitch()
	b := config.Get().Brain
	if !on {
		if b.ReplyPlayer == "" {
			return
		}
		if problem := saveReplyPlayer(""); problem != "" {
			slog.Warn("replies not moved to this device", "problem", problem)
			return
		}
		slog.Info("replies moved to this device", "kept", config.Get().Brain.ReplyPlayerKept)
		return
	}
	player := b.ReplyPlayer
	if player == "" {
		player = b.ReplyPlayerKept
	}
	if player == "" {
		slog.Warn("replies not moved: no player chosen yet; choose one on the setup page under Replies play on")
		return
	}
	if problem := saveReplyPlayer(player); problem != "" {
		slog.Warn("replies not moved to the player", "player", player, "problem", problem)
		return
	}
	slog.Info("replies moved to the player", "player", player)
}

// showReplySwitch shows where replies play now.
func showReplySwitch() {
	if replySwitch.sw != nil {
		replySwitch.sw.Set(config.Get().Brain.RepliesElsewhere())
	}
}
