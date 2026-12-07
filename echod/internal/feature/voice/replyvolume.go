package voice

import (
	"log/slog"
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// Ours (jarvis branch): the reply volume (config.Brain.ReplyVolume) as a number in Home Assistant, so an
// automation can set it by the time of day or anything else it knows. It is the volume replies are said
// at on the player in "Replies play on"; this device's own volume is the media player's, and is untouched.
// 0 leaves the player at its own volume. The setup page sets the same value and shows it here
// (ShowReplyVolume).

var replyVolume struct {
	once sync.Once
	n    *esphome.Number
}

// replyVolumeNumber is the number, made once.
func replyVolumeNumber() *esphome.Number {
	replyVolume.once.Do(func() {
		n := &esphome.Number{
			Base: esphome.Base{
				ObjectID: "reply_player_volume",
				Name:     "Reply player volume",
				Icon:     "mdi:speaker-wireless",
				Category: esphome.CategoryConfig,
			},
			Min: 0, Max: 100, Step: 1,
			Mode: esphome.NumberSlider,
		}
		n.Set(float32(config.Get().Brain.ReplyVolume))
		n.OnCommand = func(v float32) { setReplyVolume(int(v + 0.5)) }
		replyVolume.n = n
	})
	return replyVolume.n
}

// setReplyVolume saves a volume Home Assistant chose, and shows what is saved either way.
func setReplyVolume(v int) {
	if err := config.Set().Brain().SetReplyVolume(v); err != nil {
		slog.Warn("reply volume not set", "volume", v, "err", err)
	} else {
		slog.Info("setting changed", "setting", "reply_player_volume", "using", v)
	}
	ShowReplyVolume()
}

// ShowReplyVolume shows the saved reply volume in Home Assistant, after the setup page changes it.
func ShowReplyVolume() {
	replyVolumeNumber().Set(float32(config.Get().Brain.ReplyVolume))
}
