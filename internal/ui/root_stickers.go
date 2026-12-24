package ui

import (
	"context"
	"image"

	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/media"
)

type (
	stickerRecentMsg struct {
		items []domain.StickerItem
		err   error
	}
	stickerSetsMsg struct {
		sets []domain.StickerSet
		err  error
	}
	stickerSetLoadedMsg struct {
		setID int64
		items []domain.StickerItem
		err   error
	}
	stickerSentMsg struct {
		err error
	}
)

func loadRecentStickersCmd(ctx context.Context, o Owner) tea.Cmd {
	return func() tea.Msg {
		items, err := o.GetRecentStickers(ctx)
		return stickerRecentMsg{items: items, err: err}
	}
}

func loadStickerSetsCmd(ctx context.Context, o Owner) tea.Cmd {
	return func() tea.Msg {
		sets, err := o.GetStickerSets(ctx)
		return stickerSetsMsg{sets: sets, err: err}
	}
}

func loadStickerSetCmd(ctx context.Context, o Owner, set domain.StickerSet) tea.Cmd {
	return func() tea.Msg {
		items, err := o.GetStickerSet(ctx, set)
		return stickerSetLoadedMsg{setID: set.ID, items: items, err: err}
	}
}

func fetchStickerPickerPreviewCmd(ctx context.Context, o Owner, item domain.StickerItem) tea.Cmd {
	return func() tea.Msg {
		path, err := o.FetchStickerPreview(ctx, item)
		if err != nil {
			return nil
		}
		img, derr := decodeImageFile(path)
		if derr != nil {
			return nil
		}
		return PhotoReadyMsg{PhotoID: item.Doc.ID, Image: img}
	}
}

func sendStickerCmd(ctx context.Context, o Owner, chatID int64, item domain.StickerItem, replyTo, topicID int) tea.Cmd {
	return func() tea.Msg {
		_, err := o.SendSticker(ctx, chatID, item, replyTo, topicID)
		return stickerSentMsg{err: err}
	}
}

func (m *RootModel) openStickerPicker() tea.Cmd {
	var kitty *media.KittyRenderer
	if m.imageMode == media.ModeKitty && m.kittyStore != nil {
		kitty = media.NewKittyRenderer(m.kittyStore)
	}
	preview := func(docID int64) (image.Image, bool) {
		if m.imageCache == nil {
			return nil, false
		}
		return m.imageCache.Get(docID)
	}
	m.stickerPicker = components.NewStickerPicker(m.width, m.height, kitty, preview)
	return tea.Batch(
		loadRecentStickersCmd(m.ctx, m.owner),
		loadStickerSetsCmd(m.ctx, m.owner),
	)
}

func (m RootModel) previewSelectedStickerCmd() tea.Cmd {
	if m.stickerPicker == nil {
		return nil
	}
	sel, ok := m.stickerPicker.Selected()
	if !ok {
		return nil
	}
	if m.imageCache.Contains(sel.Doc.ID) {
		if m.imageMode == media.ModeKitty {
			if img, ok := m.imageCache.Get(sel.Doc.ID); ok {
				return m.transmitStickerPickerPreviewCmd(sel.Doc.ID, img)
			}
		}
		return nil
	}
	return fetchStickerPickerPreviewCmd(m.ctx, m.owner, sel)
}

func (m RootModel) transmitStickerPickerPreviewCmd(docID int64, img image.Image) tea.Cmd {
	if m.imageMode != media.ModeKitty || img == nil || m.kittyStore == nil {
		return nil
	}
	id := m.kittyStore.IDFor(docID)
	b := img.Bounds()
	cw, ch := media.CellPx()
	cols, rows := media.PhotoBox(b.Dx(), b.Dy(), 14, 10, 240, cw, ch, media.CellAspect())
	return func() tea.Msg {
		seq, err := media.TransmitSeq(id, img, cols, rows)
		if err != nil {
			return nil
		}
		return kittyEncodedMsg{photoID: docID, id: id, cols: cols, seq: seq}
	}
}
