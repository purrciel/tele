package components

import (
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
)

// ScrollAnimTickMsg advances a viewport scroll animation by one frame.
type ScrollAnimTickMsg struct{}

// ScrollAnimTickCmd schedules the next animation frame.
func ScrollAnimTickCmd() tea.Cmd {
	return tea.Tick(ScrollAnimInterval, func(time.Time) tea.Msg {
		return ScrollAnimTickMsg{}
	})
}

// Scroll animation timing: a short ease-out glide, about 100ms end to end.
// Long enough to read as motion, short enough that keys still feel immediate.
const (
	ScrollAnimFrames   = 6
	ScrollAnimInterval = 16 * time.Millisecond
)

type scrollAnim struct {
	from    float64
	to      float64
	current float64
	step    int
}

// ScrollAnimating reports whether the viewport is mid-glide.
func (ml *MessageList) ScrollAnimating() bool { return ml.scrollAnim != nil }

// CancelScrollAnim drops any running glide, snapping to the logical position.
func (ml *MessageList) CancelScrollAnim() { ml.scrollAnim = nil }

// absLine returns the absolute line offset of (idx, off) in the current list.
func (ml *MessageList) absLine(idx, off int) int {
	if idx > len(ml.items) {
		idx = len(ml.items)
	}
	line := off
	for i := 0; i < idx; i++ {
		line += ml.itemHeight(i)
	}
	return line
}

func (ml *MessageList) logicalLine() int {
	return ml.absLine(ml.viewStart, ml.lineOffset)
}

// DisplayLine is the absolute line the viewport is drawn from right now: the
// logical position when idle, or the current interpolated frame mid-glide.
func (ml *MessageList) DisplayLine() int {
	if ml.scrollAnim != nil {
		return int(math.Round(ml.scrollAnim.current))
	}
	return ml.logicalLine()
}

// displayPosition converts the displayed line back to an item index and
// within-item line offset. When idle it is the logical anchor unchanged.
func (ml *MessageList) displayPosition() (int, int) {
	if ml.scrollAnim == nil {
		return ml.viewStart, ml.lineOffset
	}
	return ml.positionAtLine(ml.DisplayLine())
}

// positionAtLine maps an absolute line offset to an item index and line offset,
// clamped to the scrollable range.
func (ml *MessageList) positionAtLine(line int) (int, int) {
	if len(ml.items) == 0 {
		return 0, 0
	}
	botIdx, botOff := ml.positionAtBottom()
	maxLine := ml.absLine(botIdx, botOff)
	if line < 0 {
		line = 0
	}
	if line > maxLine {
		line = maxLine
	}
	acc := 0
	for i := range ml.items {
		h := ml.itemHeight(i)
		if line < acc+h {
			return i, line - acc
		}
		acc += h
	}
	return botIdx, botOff
}

// StartScrollAnim starts a glide from fromLine to the current logical viewport
// position. A no-op when there is nothing to move or no viewport to move in.
func (ml *MessageList) StartScrollAnim(fromLine int) {
	target := ml.logicalLine()
	if fromLine == target || ml.viewHeight <= 0 || len(ml.items) == 0 {
		ml.scrollAnim = nil
		return
	}
	ml.scrollAnim = &scrollAnim{
		from:    float64(fromLine),
		to:      float64(target),
		current: float64(fromLine),
	}
}

// StepScrollAnim advances the glide one frame. Returns true while more frames
// remain.
func (ml *MessageList) StepScrollAnim() bool {
	a := ml.scrollAnim
	if a == nil {
		return false
	}
	a.step++
	if a.step >= ScrollAnimFrames {
		ml.scrollAnim = nil
		return false
	}
	t := float64(a.step) / float64(ScrollAnimFrames)
	eased := 1 - math.Pow(1-t, 3) // ease-out cubic
	a.current = a.from + (a.to-a.from)*eased
	return true
}
