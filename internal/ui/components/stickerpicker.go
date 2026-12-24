package components

import (
	"fmt"
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/media"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// StickerPickerAction is what the sticker picker modal returned from a key press.
type StickerPickerAction int

const (
	StickerActionNone StickerPickerAction = iota
	StickerActionClose
	StickerActionLoadSet
	StickerActionSelect
	StickerActionSend
)

// StickerPicker is a centred modal for browsing recent stickers and installed
// packs, previewing the selected sticker inline (Kitty mode), and sending it.
type StickerPicker struct {
	width   int
	height  int
	loading bool
	errMsg  string

	sets     []domain.StickerSet // installed packs; tab 0 is always Recent
	active   int                 // 0 = Recent, 1..len(sets) = sets[active-1]
	stickers map[int][]domain.StickerItem
	cursor   int

	filtering bool
	filter    string

	renderer *media.KittyRenderer
	preview  func(docID int64) (image.Image, bool)
}

// NewStickerPicker creates an empty sticker picker modal sized to w×h.
func NewStickerPicker(w, h int, renderer *media.KittyRenderer, preview func(int64) (image.Image, bool)) *StickerPicker {
	return &StickerPicker{
		width:    w,
		height:   h,
		loading:  true,
		stickers: make(map[int][]domain.StickerItem),
		renderer: renderer,
		preview:  preview,
	}
}

func (p *StickerPicker) SetSize(w, h int) { p.width, p.height = w, h }

func (p *StickerPicker) SetRecent(items []domain.StickerItem) {
	p.loading = false
	p.errMsg = ""
	p.stickers[0] = items
	if p.active == 0 && p.cursor >= len(p.filtered()) {
		p.cursor = max(len(p.filtered())-1, 0)
	}
}

func (p *StickerPicker) SetPacks(sets []domain.StickerSet) {
	p.sets = sets
}

func (p *StickerPicker) SetPackStickers(setID int64, items []domain.StickerItem) {
	p.loading = false
	p.errMsg = ""
	for i, s := range p.sets {
		if s.ID == setID {
			tab := i + 1
			p.stickers[tab] = items
			if p.active == tab && p.cursor >= len(p.filtered()) {
				p.cursor = max(len(p.filtered())-1, 0)
			}
			return
		}
	}
}

func (p *StickerPicker) SetError(msg string) {
	p.loading = false
	p.errMsg = msg
}

func (p *StickerPicker) ActiveTab() int { return p.active }

func (p *StickerPicker) ActiveSet() (domain.StickerSet, bool) {
	if p.active <= 0 || p.active > len(p.sets) {
		return domain.StickerSet{}, false
	}
	return p.sets[p.active-1], true
}

func (p *StickerPicker) HasStickersForActive() bool {
	_, ok := p.stickers[p.active]
	return ok
}

func (p *StickerPicker) filtered() []domain.StickerItem {
	items := p.stickers[p.active]
	if p.filter == "" {
		return items
	}
	q := strings.ToLower(p.filter)
	out := make([]domain.StickerItem, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Emoji), q) {
			out = append(out, it)
		}
	}
	return out
}

// Selected returns the currently highlighted sticker, if any.
func (p *StickerPicker) Selected() (domain.StickerItem, bool) {
	items := p.filtered()
	if p.cursor < 0 || p.cursor >= len(items) {
		return domain.StickerItem{}, false
	}
	return items[p.cursor], true
}

func (p *StickerPicker) cols() int {
	return 5
}

func (p *StickerPicker) totalTabs() int {
	return 1 + len(p.sets)
}

func (p *StickerPicker) Update(msg tea.KeyPressMsg) (*StickerPicker, StickerPickerAction) {
	k := keys.NormalizeKey(msg.String())

	if p.filtering {
		switch k {
		case "esc":
			p.filtering = false
			p.filter = ""
			p.cursor = 0
			return p, StickerActionSelect
		case "enter":
			p.filtering = false
			return p, StickerActionNone
		case "backspace":
			r := []rune(p.filter)
			if len(r) > 0 {
				p.filter = string(r[:len(r)-1])
				p.cursor = 0
			}
			return p, StickerActionSelect
		default:
			if msg.Text != "" {
				p.filter += msg.Text
				p.cursor = 0
				return p, StickerActionSelect
			}
		}
		return p, StickerActionNone
	}

	items := p.filtered()
	cols := p.cols()

	switch k {
	case "esc", "q":
		return p, StickerActionClose
	case "/":
		p.filtering = true
		return p, StickerActionNone
	case "tab", "]":
		if p.totalTabs() > 1 {
			p.active = (p.active + 1) % p.totalTabs()
			p.cursor = 0
			p.filter = ""
			if !p.HasStickersForActive() {
				p.loading = true
				return p, StickerActionLoadSet
			}
			return p, StickerActionSelect
		}
	case "shift+tab", "[":
		if p.totalTabs() > 1 {
			p.active = (p.active - 1 + p.totalTabs()) % p.totalTabs()
			p.cursor = 0
			p.filter = ""
			if !p.HasStickersForActive() {
				p.loading = true
				return p, StickerActionLoadSet
			}
			return p, StickerActionSelect
		}
	case "left", "h":
		if p.cursor > 0 {
			p.cursor--
			return p, StickerActionSelect
		}
	case "right", "l":
		if p.cursor+1 < len(items) {
			p.cursor++
			return p, StickerActionSelect
		}
	case "up", "k":
		if p.cursor >= cols {
			p.cursor -= cols
			return p, StickerActionSelect
		}
	case "down", "j":
		if p.cursor+cols < len(items) {
			p.cursor += cols
			return p, StickerActionSelect
		}
	case "enter":
		if _, ok := p.Selected(); ok {
			return p, StickerActionSend
		}
	}
	return p, StickerActionNone
}

func stickerBadge(s domain.StickerItem) string {
	switch {
	case s.IsVideo():
		return "▶"
	case s.IsAnimated():
		return "✦"
	default:
		return " "
	}
}

func stickerFormatLabel(s domain.StickerItem) string {
	switch {
	case s.IsVideo():
		return "WEBM"
	case s.IsAnimated():
		return "TGS"
	default:
		return "WEBP"
	}
}

func (p *StickerPicker) View() string {
	boxW := min(max(p.width-8, 48), 78)
	boxH := min(max(p.height-6, 14), 22)
	innerW := boxW - 2
	innerH := boxH - 2

	leftW := min(22, innerW/3)
	rightW := innerW - leftW - 3 // separator " │ "
	if rightW < 20 {
		rightW = 20
	}

	// Build left pack list.
	leftLines := make([]string, 0, innerH)
	tabNames := make([]string, 0, p.totalTabs())
	tabNames = append(tabNames, "Recent")
	for _, s := range p.sets {
		tabNames = append(tabNames, s.Title)
	}
	startTab := 0
	if p.active >= innerH-1 {
		startTab = p.active - (innerH - 2)
	}
	for i := startTab; i < len(tabNames) && len(leftLines) < innerH-1; i++ {
		name := TruncateText(tabNames[i], leftW-2)
		line := " " + name
		if w := lipgloss.Width(line); w < leftW {
			line += theme.Pad(leftW - w)
		}
		if i == p.active {
			line = theme.S().SearchActiveRow.Render(line)
		} else {
			line = theme.S().HelpDesc.Render(line)
		}
		leftLines = append(leftLines, line)
	}

	// Build right sticker grid + preview.
	rightLines := make([]string, 0, innerH)
	header := "Recent"
	if s, ok := p.ActiveSet(); ok {
		header = fmt.Sprintf("%s (%d)", s.Title, s.Count)
	}
	if p.filtering || p.filter != "" {
		header += "  /" + p.filter
		if p.filtering {
			header += "▌"
		}
	}
	rightLines = append(rightLines, theme.S().HelpTitle.Render(TruncateText(header, rightW)))

	items := p.filtered()
	switch {
	case p.loading:
		rightLines = append(rightLines, theme.S().Timestamp.Render("Loading stickers…"))
	case p.errMsg != "":
		rightLines = append(rightLines, theme.S().HelpDesc.Render(TruncateText(p.errMsg, rightW)))
	case len(items) == 0:
		rightLines = append(rightLines, theme.S().Timestamp.Render("No stickers"))
	default:
		cols := p.cols()
		cellW := max(rightW/cols, 5)
		gridRows := max(innerH-8, 3)
		curRow := p.cursor / cols
		startRow := 0
		if curRow >= gridRows {
			startRow = curRow - gridRows + 1
		}
		for r := startRow; r < startRow+gridRows && r*cols < len(items); r++ {
			var rowBuf strings.Builder
			for c := 0; c < cols; c++ {
				idx := r*cols + c
				if idx >= len(items) {
					break
				}
				it := items[idx]
				em := it.Emoji
				if em == "" {
					em = "□"
				}
				cell := em + stickerBadge(it)
				if w := lipgloss.Width(cell); w < cellW {
					cell += theme.Pad(cellW - w)
				}
				if idx == p.cursor {
					rowBuf.WriteString(theme.S().SearchActiveRow.Render(cell))
				} else {
					rowBuf.WriteString(theme.S().HelpDesc.Render(cell))
				}
			}
			rightLines = append(rightLines, rowBuf.String())
		}

		// Selected sticker info + Kitty preview.
		if sel, ok := p.Selected(); ok {
			info := fmt.Sprintf("Selected: %s  [%s]", sel.Emoji, stickerFormatLabel(sel))
			rightLines = append(rightLines, theme.S().Timestamp.Render(TruncateText(info, rightW)))
			if p.renderer != nil && p.preview != nil {
				if img, ok := p.preview(sel.Doc.ID); ok && img != nil {
					pCols := min(14, rightW)
					art := p.renderer.Render(sel.Doc.ID, img, pCols)
					for _, ln := range art {
						if len(rightLines) >= innerH {
							break
						}
						rightLines = append(rightLines, ln)
					}
				}
			}
		}
	}

	// Combine left + right columns.
	rows := make([]string, innerH)
	sep := theme.S().Timestamp.Render(" │ ")
	for i := 0; i < innerH; i++ {
		l := theme.Pad(leftW)
		if i < len(leftLines) {
			l = leftLines[i]
		}
		r := ""
		if i < len(rightLines) {
			r = rightLines[i]
		}
		rows[i] = l + sep + r
	}
	body := strings.Join(rows, "\n")
	hint := OverlayHint([][2]string{
		{"tab", "pack"},
		{"hjkl", "move"},
		{"/", "emoji"},
		{"enter", "send"},
		{"esc", "close"},
	}, theme.T().SurfaceHelp)
	box := RenderBox(body, theme.S().HelpTitle.Render("Stickers"), "", hint, "",
		lipgloss.RoundedBorder(), theme.T().BorderOverlay, boxW, boxH)
	return box
}
