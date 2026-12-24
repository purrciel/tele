package core

import (
	"context"
	"fmt"
	"os"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/telerr"
)

func stickerPreviewKey(docID int64, thumb bool) string {
	if thumb {
		return fmt.Sprintf("sticker-thumb-%d", docID)
	}
	return fmt.Sprintf("sticker-full-%d", docID)
}

// GetRecentStickers returns the account's recently used stickers.
func (o *Owner) GetRecentStickers(ctx context.Context) ([]domain.StickerItem, error) {
	if o.client == nil {
		return nil, &telerr.Error{Kind: telerr.Internal, Op: "get recent stickers", Detail: "not connected"}
	}
	return o.client.GetRecentStickers(ctx)
}

// GetStickerSets returns all installed sticker packs on the account.
func (o *Owner) GetStickerSets(ctx context.Context) ([]domain.StickerSet, error) {
	if o.client == nil {
		return nil, &telerr.Error{Kind: telerr.Internal, Op: "get sticker sets", Detail: "not connected"}
	}
	return o.client.GetStickerSets(ctx)
}

// GetStickerSet returns all stickers in the named pack.
func (o *Owner) GetStickerSet(ctx context.Context, set domain.StickerSet) ([]domain.StickerItem, error) {
	if o.client == nil {
		return nil, &telerr.Error{Kind: telerr.Internal, Op: "get sticker set", Detail: "not connected"}
	}
	return o.client.GetStickerSet(ctx, set)
}

// SendSticker sends an existing sticker document to chatID without re-uploading.
func (o *Owner) SendSticker(ctx context.Context, chatID int64, sticker domain.StickerItem, replyToMsgID, topicID int) (int, error) {
	chat, ok := o.state.Store().GetChat(chatID)
	if !ok {
		return 0, &telerr.Error{Kind: telerr.PeerNotFound, Op: "send sticker"}
	}
	id, err := o.client.SendSticker(ctx, chat.Peer, sticker, replyToMsgID, topicID)
	if err != nil {
		return 0, err
	}
	o.sendOfflineAsync()
	return id, nil
}

// FetchStickerPreview downloads and caches a sticker's preview image (full WEBP
// for static stickers, thumbnail for .webm/.tgs stickers) and returns the path.
func (o *Owner) FetchStickerPreview(ctx context.Context, sticker domain.StickerItem) (string, error) {
	if o.media == nil || o.media.cache == nil {
		return "", &telerr.Error{Kind: telerr.Internal, Op: "fetch sticker preview", Detail: "no media cache"}
	}
	useThumb := !sticker.IsStatic()
	if useThumb && sticker.Doc.ThumbSize == "" {
		return "", &telerr.Error{Kind: telerr.NotFound, Op: "fetch sticker preview", Detail: "no thumbnail"}
	}
	key := stickerPreviewKey(sticker.Doc.ID, useThumb)
	if p, ok := o.media.cache.Path(key); ok {
		return p, nil
	}
	return o.media.cache.Put(key, func(file *os.File) error {
		if useThumb {
			return o.client.DownloadDocumentThumbToFile(ctx, sticker.Doc, file)
		}
		return o.client.DownloadDocumentToFile(ctx, sticker.Doc, file)
	})
}
