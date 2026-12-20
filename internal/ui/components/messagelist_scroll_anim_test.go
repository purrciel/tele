package components

import (
	"fmt"
	"testing"
	"time"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func animationMessages(n int) []domain.Message {
	msgs := make([]domain.Message, n)
	for i := range msgs {
		msgs[i] = domain.Message{ID: i + 1, ChatID: 1, Text: fmt.Sprintf("message %d", i+1), Date: time.Unix(int64(i), 0)}
	}
	return msgs
}

func TestMessageList_ScrollAnimationGlidesAndSettles(t *testing.T) {
	ml := NewMessageList(6, 40)
	ml.SetMessages(animationMessages(20))
	beforeView := ml.View()
	beforeLine := ml.DisplayLine()

	ml.ScrollUpBy(8)
	target := ml.DisplayLine()
	require.NotEqual(t, beforeLine, target)
	require.NotEqual(t, beforeView, ml.View(), "the logical target is the new position")

	ml.StartScrollAnim(beforeLine)
	require.True(t, ml.ScrollAnimating())
	assert.Equal(t, beforeLine, ml.DisplayLine(), "the glide starts from the previous frame")
	assert.Equal(t, beforeView, ml.View(), "the first animated frame is the old position")

	frames := 0
	for ml.StepScrollAnim() {
		frames++
		line := ml.DisplayLine()
		assert.GreaterOrEqual(t, line, target)
		assert.LessOrEqual(t, line, beforeLine)
	}
	assert.False(t, ml.ScrollAnimating())
	assert.Equal(t, target, ml.DisplayLine(), "settles on the logical target")
	assert.GreaterOrEqual(t, frames, 2, "the glide takes more than one frame")
	assert.NotEqual(t, beforeView, ml.View(), "the final frame shows the new position")
}

func TestMessageList_ScrollAnimationCancelledByContentChange(t *testing.T) {
	ml := NewMessageList(6, 40)
	ml.SetMessages(animationMessages(20))
	before := ml.DisplayLine()
	ml.ScrollUpBy(8)
	ml.StartScrollAnim(before)
	require.True(t, ml.ScrollAnimating())

	ml.SetMessages(animationMessages(10))
	assert.False(t, ml.ScrollAnimating(), "new content cancels a glide whose line targets went stale")
}

func TestMessageList_ScrollAnimationNoopWhenNothingMoved(t *testing.T) {
	ml := NewMessageList(6, 40)
	ml.SetMessages(animationMessages(3))
	line := ml.DisplayLine()
	ml.StartScrollAnim(line)
	assert.False(t, ml.ScrollAnimating())
}
