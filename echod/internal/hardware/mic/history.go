package mic

import (
	"math"
	"sync"
	"time"
)

// History is how much recent audio a turn sends before its live frames. Detection can only fire
// once the wake word has been spoken, and speech runs straight on into the request, so without this
// the first syllables of "turn on the kitchen light" are gone before anything is streaming.
//
// It is a compromise in both directions: too little and the first word of the request is missing,
// too much and the tail of the wake word is transcribed as part of the request, which can stop it
// matching an intent.
const History = 250 * time.Millisecond

// Confirming is how much a wake the device was not sure of sends ahead of it when Home Assistant is asked
// to confirm it: the whole word and what led up to it, which is what a wake word engine needs to hear to
// score the word at all.
const Confirming = 2 * time.Second

// ConfirmHistory is how far before the device's own candidate score a turn confirmed by Home Assistant
// reaches (#832): a wake word heard faintly enough to stay under the device's threshold can peak on Home
// Assistant's engine late in the two seconds openWatch sent it, after the first words of the request
// ("turn off...") were already spoken, and 250 ms before the local ask left those words in the wake word
// stage instead of speech-to-text. Kept inside Confirming, and clamped to when the device last made a
// sound or lent the microphones out.
const ConfirmHistory = 1750 * time.Millisecond

// CandidateFor is the longest an utterance stays a wake word candidate before detect asks about it
// anyway (detect's CandidateFor, which is this). Here so voice, which detect imports, can read it too.
const CandidateFor = 600 * time.Millisecond

// Held is how far back a turn can reach after a wake word held back while another device asked Home
// Assistant about one it was not sure of (feature/nearest, #685, #832), or while Home Assistant took its
// time to confirm one this device was not sure of (#795): the pre-ask audio, the word, the wait, and the
// request said straight after the word.
//
// The longest such wait is the candidate settling (CandidateFor, 0.6 s), Home Assistant's
// engine starting and hearing it (voice's confirmStartFor and confirmFor, 2 s and 3 s) and the devices
// deciding which answers (voice's decideMost, 2.5 s), and the turn then reaches ConfirmHistory before the
// candidate: 9.85 s. At four seconds a confirm that came late lost the lead-in and then the first words
// of the request. The ring is 16 kHz mono int16, 32 KB a second, and there is one (the one Source), so
// ten seconds costs 320 KB, 192 KB more than four did, which a Dot's 512 MB does not notice.
const Held = 10 * time.Second

// The ring holds the longest of these, whatever is being sent of it. Ours needed two seconds of it for
// the recording a turn keeps, which wants the wake word whole: detection fires around half a second
// after the word has ended, and the word itself is half a second or more, so a ring of one second held
// its tail and lost its start (measured on the lounge Dot, 24 September 2026). Held's ten cover that.
const historySamples = int(Held/time.Second) * Rate

// historyFrames is the same ring counted in frames, for the loudness kept beside the samples.
const historyFrames = historySamples / FrameSamples

// history is a ring of the most recently captured mono samples.
//
// Beside it, one number a frame for how loud that frame was: once as it came off the microphones and
// once as it went into the ring, after leveling. The second is what the wake models heard; the
// first is the room, before any gain was put on it. The two together are how a word said in this
// room is told from the same word heard through a wall and lifted by the leveler (see Loudness).
type history struct {
	mu     sync.Mutex
	buf    [historySamples]int16
	at     int
	filled bool

	// Mean square of each frame, before and after leveling, oldest overwritten first. frameAt is
	// where the next frame goes and frames how many are held, capped at the ring's size.
	before, after [historyFrames]float64
	frameAt       int
	frames        int
	// total is the monotonic count of mono samples written to the ring since startup.
	total uint64
}

func (h *history) add(frame []int16, before float64) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()

	pos := h.total
	for _, s := range frame {
		h.buf[h.at] = s
		h.at++
		if h.at == len(h.buf) {
			h.at, h.filled = 0, true
		}
	}

	h.before[h.frameAt], h.after[h.frameAt] = before, framePower(frame)
	h.frameAt = (h.frameAt + 1) % historyFrames
	h.frames = min(h.frames+1, historyFrames)
	h.total += uint64(len(frame))
	return pos
}

func (h *history) totalSamples() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.total
}

func (h *history) buffered() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.filled {
		return len(h.buf)
	}
	return h.at
}

// fromSample returns the samples currently held in the ring starting at max(fromSample, oldest)
// through the latest written sample. It returns the copied samples along with the actual start and
// end monotonic sample positions.
func (h *history) fromSample(fromSample uint64) ([]int16, uint64, uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	end := h.total
	have := uint64(len(h.buf))
	if !h.filled {
		have = uint64(h.at)
	}
	oldest := end - have
	if fromSample >= end {
		return nil, end, end
	}
	start := max(fromSample, oldest)
	want := int(end - start)
	out := make([]int16, 0, want)
	idx := h.at - want
	if idx < 0 {
		idx += len(h.buf)
	}
	for i := range want {
		out = append(out, h.buf[(idx+i)%len(h.buf)])
	}
	return out, start, end
}

// framePower is a frame's power against full scale, which is what a level in dBFS is made from. (It was
// meanSquare until upstream's canceller took that name for the same sum at int16 scale.)
func framePower(frame []int16) float64 {
	if len(frame) == 0 {
		return 0
	}
	var sum float64
	for _, s := range frame {
		v := float64(s) / fullScale
		sum += v * v
	}
	return sum / float64(len(frame))
}

// WordWindow is how much audio a word's loudness is measured over: the loudest stretch this long in
// the audio before a wake. About the length of a stressed syllable, so it finds the word rather than
// averaging it with the silence either side.
const WordWindow = 240 * time.Millisecond

// Loudness is how loud the wake word was, in dBFS, measured over the loudest WordWindow of the audio
// before a detection.
type Loudness struct {
	// Heard is the word as the wake models heard it and as a recording holds it, after leveling.
	Heard float64
	// Raw is the same stretch before leveling: the word as it reached the microphones. Heard minus
	// Raw is the gain the leveler had on at the time.
	Raw float64
	// Floor is the room's own noise as the leveler tracks it (Source.Floor), for telling a quiet
	// word in a quiet room from one in a noisy room.
	Floor float64
}

// silentDB stands for a level with no power in it at all, where the logarithm has nothing to say.
const silentDB = -120.0

func dbOf(power float64) float64 {
	if power <= 0 {
		return silentDB
	}
	return max(10*math.Log10(power), silentDB)
}

// loudest finds the loudest WordWindow in the last d of frames, as it was heard, and reports that
// stretch both as heard and as it came in. Both are measured over the same frames so their difference
// is the gain rather than two unrelated moments.
func (h *history) loudest(d time.Duration) (heard, raw float64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	span := min(int(d/(time.Second/(Rate/FrameSamples))), h.frames)
	window := max(int(WordWindow/(time.Second/(Rate/FrameSamples))), 1)
	if span == 0 {
		return silentDB, silentDB
	}
	window = min(window, span)

	// Oldest first over the span, so a window is a run of consecutive frames.
	start := (h.frameAt - span + historyFrames) % historyFrames
	at := func(i int) int { return (start + i) % historyFrames }

	var sumAfter, sumBefore float64
	for i := range window {
		sumAfter += h.after[at(i)]
		sumBefore += h.before[at(i)]
	}
	bestAfter, bestBefore := sumAfter, sumBefore
	for i := window; i < span; i++ {
		sumAfter += h.after[at(i)] - h.after[at(i-window)]
		sumBefore += h.before[at(i)] - h.before[at(i-window)]
		if sumAfter > bestAfter {
			bestAfter, bestBefore = sumAfter, sumBefore
		}
	}
	return dbOf(bestAfter / float64(window)), dbOf(bestBefore / float64(window))
}

// recent returns up to d of the most recent audio, oldest first.
func (h *history) recent(d time.Duration) []int16 {
	want := int(d/time.Millisecond) * Rate / 1000

	h.mu.Lock()
	defer h.mu.Unlock()

	have := len(h.buf)
	if !h.filled {
		have = h.at
	}
	want = min(want, have)

	out := make([]int16, 0, want)
	// Walk back from the write position, wrapping, then hand it over oldest first.
	start := h.at - want
	if start < 0 {
		start += len(h.buf)
	}
	for i := range want {
		out = append(out, h.buf[(start+i)%len(h.buf)])
	}
	return out
}

// remember keeps a frame as it went out, with how loud it was before leveling touched it.
func (s *Source) remember(frame []int16, before float64) uint64 { return s.history.add(frame, before) }

// Loudness is how loud the loudest WordWindow of the last d was, as heard and as it came in, and how
// loud the room is. Asked at a wake, it says how loud the wake word was.
func (s *Source) Loudness(d time.Duration) Loudness {
	heard, raw := s.history.loudest(d)
	l := Loudness{Heard: heard, Raw: raw, Floor: silentDB}
	if s.leveler != nil {
		l.Floor = s.Floor()
	}
	return l
}

// StampedFrame is one captured mono frame paired with the monotonic sample position of its first
// sample in the history ring and the wall-clock time it was published. Add-on wake word detection
// maps mic.sock sequence numbers onto these positions so a reported wake slices the exact PCM boundary.
type StampedFrame struct {
	Samples   []int16
	SamplePos uint64
	At        time.Time
}

// TotalSamples returns the monotonic count of mono samples published into the history ring so far.
func (s *Source) TotalSamples() uint64 { return s.history.totalSamples() }

// Buffered returns how many mono samples are currently held in the history ring.
func (s *Source) Buffered() int { return s.history.buffered() }

// Recent returns up to d of the audio captured before now, oldest first. A turn sends this ahead of
// its live frames so the speech that ran on from the wake word is not lost.
func (s *Source) Recent(d time.Duration) []int16 { return s.history.recent(d) }

// ListenHistory subscribes and copies up to d of recent audio at the same capture
// boundary. The first live frame follows the history without a gap or overlap.
// Live delivery has the same bounded queue and drop policy as Listen.
func (s *Source) ListenHistory(name string, d time.Duration) (<-chan []int16, []int16, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames, unlisten := s.listenLocked(name)
	var pre []int16
	if d > 0 {
		pre = s.Recent(d)
	}
	return frames, pre, unlisten
}

// ListenFromSample subscribes and copies the history held in the ring from fromSample up to the
// current capture boundary, atomically with the live subscription so the first live frame follows
// endSample without a gap or overlap. If fromSample has already been evicted, startSample is clamped
// to the oldest sample still held; if fromSample is at or past the boundary, pre is nil and
// startSample equals endSample.
func (s *Source) ListenFromSample(name string, fromSample uint64) (<-chan []int16, []int16, uint64, uint64, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames, unlisten := s.listenLocked(name)
	pre, start, end := s.history.fromSample(fromSample)
	return frames, pre, start, end, unlisten
}
