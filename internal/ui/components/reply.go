package components

import (
	"strings"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

func mediaPreviewLabel(ref *domain.MediaRef) string {
	if ref == nil {
		return ""
	}
	switch ref.Kind {
	case domain.MediaPhoto:
		return "[Photo]"
	case domain.MediaVideo:
		return "[Video]"
	case domain.MediaVideoNote:
		return "[Video note]"
	case domain.MediaVoice:
		return "[Voice]"
	case domain.MediaAudio:
		if ref.Title != "" {
			return "[Audio] " + ref.Title
		}
		return "[Audio]"
	case domain.MediaSticker:
		if ref.Emoji != "" {
			return "[Sticker " + ref.Emoji + "]"
		}
		return "[Sticker]"
	case domain.MediaGIF:
		return "[GIF]"
	case domain.MediaFile:
		if ref.FileName != "" {
			return "[File] " + ref.FileName
		}
		return "[File]"
	case domain.MediaLocation:
		return "[Location]"
	case domain.MediaUnsupported:
		if ref.Noun != "" {
			return "[" + ref.Noun + "]"
		}
		return "[Media]"
	default:
		return ""
	}
}

func previewSnippet(msg domain.Message) string {
	snippet := msg.Text
	if idx := strings.IndexByte(snippet, '\n'); idx >= 0 {
		snippet = snippet[:idx]
	}
	if label := mediaPreviewLabel(msg.Media); label != "" {
		if snippet == "" {
			snippet = label
		} else {
			snippet = label + " " + snippet
		}
	}
	return TruncateText(snippet, 39)
}

// BuildEditPreview returns a two-line preview string for the edit bar above the composer:
//
//	line 1: "▌ Edit Message"
//	line 2: "▌ first-line-of-text (truncated to 40 runes)"
func BuildEditPreview(msg domain.Message) string {
	snippet := previewSnippet(msg)
	nameLine := quoteGlyph + theme.S().NameEditing.Render("Edit Message")
	snippetLine := quoteGlyph + theme.S().Quote.Render(snippet)
	return nameLine + "\n" + snippetLine
}

// BuildReplyPreview returns a two-line preview string for the reply bar above the composer:
//
//	line 1: "▌ SenderName"
//	line 2: "▌ first-line-of-text (truncated to 40 runes)"
func BuildReplyPreview(msg domain.Message) string {
	name := msg.SenderName
	if name == "" {
		if msg.IsOut {
			name = "You"
		} else {
			name = "?"
		}
	}

	snippet := previewSnippet(msg)

	nameLine := quoteGlyph + theme.S().NameIncoming.Render(name)
	snippetLine := quoteGlyph + theme.S().Quote.Render(snippet)
	return nameLine + "\n" + snippetLine
}
