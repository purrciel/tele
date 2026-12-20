package keys

import "sort"

// Resolve returns the Action for the given key in ctx, falling back to
// ContextGlobal. If the raw key matches nothing, it is retried after translating
// a non-Latin keyboard layout to its Latin equivalent (same physical key).
func (km KeyMap) Resolve(ctx Context, key string) Action {
	if a := km.resolveExact(ctx, key); a != ActionNone {
		return a
	}
	if nk := NormalizeKey(key); nk != key {
		return km.resolveExact(ctx, nk)
	}
	return ActionNone
}

func (km KeyMap) resolveExact(ctx Context, key string) Action {
	if ctxMap, ok := km[ctx]; ok {
		if action, ok := ctxMap[key]; ok {
			return action
		}
	}
	if global, ok := km[ContextGlobal]; ok {
		if action, ok := global[key]; ok {
			return action
		}
	}
	return ActionNone
}

// preferredKeys names the key hints display for an action when it is bound in
// the context. The map is deliberately limited to navigation and mode keys:
// everything else keeps the shortest-binding rule.
var preferredKeys = map[Action]string{
	ActionDown:           "down",
	ActionUp:             "up",
	ActionCursorDown:     "down",
	ActionCursorUp:       "up",
	ActionGoTop:          "home",
	ActionGoBottom:       "end",
	ActionScrollHalfDown: "pgdown",
	ActionScrollHalfUp:   "pgup",
	ActionConfirm:        "enter",
	ActionCancel:         "esc",
	ActionFocusNext:      "tab",
	ActionFocusPrev:      "shift+tab",
}

// KeyFor returns the preferred key bound to action in ctx.
// A canonical navigation key (arrows, PgUp/PgDn, Home/End, Tab, Enter, Esc)
// wins when bound; otherwise the shortest key is chosen, ties broken
// alphabetically. Returns "" if no binding exists.
// Does not fall back to ContextGlobal.
func (km KeyMap) KeyFor(ctx Context, action Action) string {
	ctxMap, ok := km[ctx]
	if !ok {
		return ""
	}
	// Navigation has a canonical key that is friendlier than the shortest
	// alias: arrows over vim letters, PgUp/PgDn over ctrl chords, Enter/Esc
	// over their letters. Hints and the help screen show that key when it is
	// bound, while the aliases keep working.
	if pref, ok := preferredKeys[action]; ok {
		if a, ok := ctxMap[pref]; ok && a == action {
			return pref
		}
	}
	var candidates []string
	for key, a := range ctxMap {
		if a == action {
			candidates = append(candidates, key)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.Slice(candidates, func(i, j int) bool {
		li, lj := len(candidates[i]), len(candidates[j])
		if li != lj {
			return li < lj
		}
		return candidates[i] < candidates[j]
	})
	return candidates[0]
}
