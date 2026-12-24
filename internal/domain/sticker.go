package domain

// StickerSet describes an installed Telegram sticker pack.
type StickerSet struct {
	ID         int64
	AccessHash int64
	Title      string
	ShortName  string
	Count      int
	Emoji      bool
}

// StickerItem describes a single sticker document that can be previewed and sent.
type StickerItem struct {
	Doc   DocumentRef
	Emoji string
}

// IsStatic reports whether the sticker is a static WEBP image.
func (s StickerItem) IsStatic() bool {
	return s.Doc.MimeType == "image/webp"
}

// IsVideo reports whether the sticker is a .webm video sticker.
func (s StickerItem) IsVideo() bool {
	return s.Doc.MimeType == "video/webm"
}

// IsAnimated reports whether the sticker is a .tgs (Lottie) sticker.
func (s StickerItem) IsAnimated() bool {
	return s.Doc.MimeType == "application/x-tgsticker"
}
