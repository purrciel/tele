package tg

import (
	"context"

	"github.com/gotd/td/tg"

	"github.com/sorokin-vladimir/tele/internal/domain"
)

func stickerItemFromDoc(raw tg.DocumentClass) (domain.StickerItem, bool) {
	doc, ok := raw.(*tg.Document)
	if !ok {
		return domain.StickerItem{}, false
	}
	var emoji string
	for _, a := range doc.Attributes {
		if st, ok := a.(*tg.DocumentAttributeSticker); ok {
			emoji = st.Alt
			break
		}
	}
	ref := buildDocumentRef(doc)
	return domain.StickerItem{
		Doc:   *ref,
		Emoji: emoji,
	}, true
}

// GetRecentStickers fetches the user's recently used stickers from Telegram.
func (c *GotdClient) GetRecentStickers(ctx context.Context) ([]domain.StickerItem, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}
	var out []domain.StickerItem
	err = WithRetry(ctx, func() error {
		res, err := api.MessagesGetRecentStickers(ctx, &tg.MessagesGetRecentStickersRequest{})
		if err != nil {
			return err
		}
		recent, ok := res.(*tg.MessagesRecentStickers)
		if !ok {
			out = nil
			return nil
		}
		out = make([]domain.StickerItem, 0, len(recent.Stickers))
		for _, raw := range recent.Stickers {
			if item, ok := stickerItemFromDoc(raw); ok {
				out = append(out, item)
			}
		}
		return nil
	})
	return out, err
}

// GetStickerSets fetches all sticker packs installed on the account.
func (c *GotdClient) GetStickerSets(ctx context.Context) ([]domain.StickerSet, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}
	var out []domain.StickerSet
	err = WithRetry(ctx, func() error {
		res, err := api.MessagesGetAllStickers(ctx, 0)
		if err != nil {
			return err
		}
		all, ok := res.(*tg.MessagesAllStickers)
		if !ok {
			out = nil
			return nil
		}
		out = make([]domain.StickerSet, 0, len(all.Sets))
		for _, s := range all.Sets {
			out = append(out, domain.StickerSet{
				ID:         s.ID,
				AccessHash: s.AccessHash,
				Title:      s.Title,
				ShortName:  s.ShortName,
				Count:      s.Count,
				Emoji:      s.Emojis,
			})
		}
		return nil
	})
	return out, err
}

// GetStickerSet fetches all stickers belonging to a specific sticker pack.
func (c *GotdClient) GetStickerSet(ctx context.Context, set domain.StickerSet) ([]domain.StickerItem, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return nil, err
	}
	var out []domain.StickerItem
	err = WithRetry(ctx, func() error {
		res, err := api.MessagesGetStickerSet(ctx, &tg.MessagesGetStickerSetRequest{
			Stickerset: &tg.InputStickerSetID{
				ID:         set.ID,
				AccessHash: set.AccessHash,
			},
		})
		if err != nil {
			return err
		}
		ss, ok := res.(*tg.MessagesStickerSet)
		if !ok {
			out = nil
			return nil
		}
		out = make([]domain.StickerItem, 0, len(ss.Documents))
		for _, raw := range ss.Documents {
			if item, ok := stickerItemFromDoc(raw); ok {
				out = append(out, item)
			}
		}
		return nil
	})
	return out, err
}

// SendSticker sends an existing sticker document to peer without re-uploading.
func (c *GotdClient) SendSticker(ctx context.Context, peer domain.Peer, sticker domain.StickerItem, replyToMsgID, topicID int) (int, error) {
	return c.SendMedia(ctx, SendMediaParams{
		Peer: peer,
		Media: &tg.InputMediaDocument{
			ID: &tg.InputDocument{
				ID:            sticker.Doc.ID,
				AccessHash:    sticker.Doc.AccessHash,
				FileReference: sticker.Doc.FileReference,
			},
		},
		ReplyToMsgID: replyToMsgID,
		TopicID:      topicID,
		RandomID:     NewRandomID(),
	})
}
