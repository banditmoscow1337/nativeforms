package font

import (
	"image"
	"math"
	"strings"
	"unicode/utf8"
)

// Layout gives callers independent slices; package painting uses LayoutShared
// while building its synchronous command list.
func (ctx *Context) Layout(text string, request Spec) TextLayout {
	line := ctx.LayoutSharedCarets(text, request)
	line.Carets = append([]float32(nil), line.Carets...)
	line.Glyphs = append([]PositionedGlyph(nil), line.Glyphs...)
	return line
}

// LayoutShared returns a cached [TextLayout] without computing caret offsets;
// callers must not mutate the returned slices.
func (ctx *Context) LayoutShared(text string, request Spec) TextLayout {
	return ctx.layoutInternal(text, request, false)
}

// LayoutSharedCarets returns a cached [TextLayout] with per-rune caret offsets
// populated; callers must not mutate the returned slices.
func (ctx *Context) LayoutSharedCarets(text string, request Spec) TextLayout {
	return ctx.layoutInternal(text, request, true)
}

func (ctx *Context) layoutInternal(text string, request Spec, needCarets bool) TextLayout {
	spec := NormalSpec(request)
	if ctx == nil {
		var carets []float32
		if needCarets {
			carets = make([]float32, utf8.RuneCountInString(text)+1)
		}
		line := TextLayout{Carets: carets}
		line.Ascent, line.Descent, line.LineGap = spec.Size*0.85, spec.Size*0.25, spec.Size*0.1
		return line
	}
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	key := layoutKey{spec: layoutCacheSpec(spec), text: text}
	if entry := ctx.layouts[key]; entry != nil {
		ctx.layoutHits++
		ctx.touchLayout(entry)
		if needCarets && len(entry.line.Carets) == 0 {
			n := utf8.RuneCountInString(text)
			carets := make([]float32, n+1)
			order := ctx.orderedFaces(spec)
			ctx.stepAdvanceLocked(text, spec, order, carets)
			entry.line.Carets = carets
			extra := cap(carets) * 4
			entry.bytes += extra
			ctx.layoutBytes += extra
			ctx.evictLayouts()
		}
		return entry.line
	}
	ctx.layoutMisses++
	var runeStack [128]rune
	r := StringToRunesInto(text, runeStack[:0])
	visibleEstimate := 0
	for _, ch := range r {
		if !isSpaceFast(ch) && !invisibleRune(ch) {
			visibleEstimate++
		}
	}
	var line TextLayout
	if needCarets {
		line.Carets = make([]float32, len(r)+1)
	}
	if visibleEstimate > 0 {
		line.Glyphs = make([]PositionedGlyph, 0, visibleEstimate)
	}
	order := ctx.orderedFaces(spec)
	line.Ascent, line.Descent, line.LineGap = ctx.lineMetricsLocked(spec, order)
	invScale := 1.0 / spec.Scale

	var priorFace = -1
	var priorID uint16
	var priorAdvance float32
	var singleSlice [1]rune
	var idsStack [8]uint16
	var markStack [8]int
	for at := 0; at < len(r); {
		end := NextGrapheme(r, at)
		cluster := ctx.maybeComposeCluster(r[at:end], order, &singleSlice)
		var index int
		var ids []uint16
		var markFaces []int
		var ok bool
		if len(cluster) == 1 {
			var singleID uint16
			index, singleID, ok = ctx.faceForSingle(cluster[0], order)
			if ok {
				idsStack[0] = singleID
				markStack[0] = index
				ids = idsStack[:1]
				markFaces = markStack[:1]
			}
		} else {
			index, ids, ok = ctx.faceFor(cluster, order)
			if len(cluster) <= len(markStack) {
				markFaces = markStack[:len(cluster)]
			} else {
				markFaces = make([]int, len(cluster))
			}
			if !ok {
				baseIdx, baseID, baseOK := ctx.faceForSingle(cluster[0], order)
				if baseOK {
					index, ok = baseIdx, true
					markFaces[0] = index
					if len(cluster) <= len(idsStack) {
						ids = idsStack[:len(cluster)]
					} else {
						ids = make([]uint16, len(cluster))
					}
					ids[0] = baseID
					for j := 1; j < len(cluster); j++ {
						markFaces[j], ids[j] = -1, 0
						if source, mark, found := ctx.faceForSingle(cluster[j], order); found {
							markFaces[j], ids[j] = source, mark
						}
					}
				}
			} else {
				for j := range markFaces {
					markFaces[j] = index
				}
			}
		}
		if ok && index == priorFace && len(ids) > 0 {
			kern := ctx.faces[index].face.atlasKerning(priorID, ids[0]) * spec.Size
			line.Advance += maxFloat32(-priorAdvance, kern)
		}
		if needCarets {
			for i := at; i < end; i++ {
				line.Carets[i] = line.Advance
			}
		}
		if !ok {
			character := r[at]
			if character > 126 || character < 32 {
				character = '?'
			}
			advance := fallbackClusterAdvance(r[at], spec.Size)
			if advance > 0 && !isSpaceFast(r[at]) {
				if mask, ox, oy := ctx.fallbackMaskFor(character, spec); mask != nil {
					b := mask.Bounds()
					line.Glyphs = append(line.Glyphs, PositionedGlyph{
						Mask: mask, X: line.Advance + ox*invScale, Y: oy * invScale,
						W: float32(b.Dx()) * invScale, H: float32(b.Dy()) * invScale,
						Scale: spec.Scale, Face: -1,
					})
				}
			}
			line.Advance += advance
			priorFace = -1
			at = end
			continue
		}
		face := ctx.faces[index].face
		baseAdvance := float32(0)
		for i, character := range cluster {
			if invisibleRune(character) {
				continue
			}
			id := ids[i]
			space := isSpaceFast(character)
			if i == 0 {
				baseAdvance = face.advance(id) * spec.Size
				if space && id == 0 {
					baseAdvance = spec.Size * 0.33
				}
				if character == '\t' {
					baseAdvance = spec.Size * 0.33 * 4
				}
			}
			if space {
				continue
			}
			source := markFaces[i]
			var mask *image.Alpha
			var ox, oy float32
			if source >= 0 && id != 0 {
				mask, ox, oy = ctx.maskFor(source, id, spec)
			}
			if i > 0 && mask == nil {
				mask, ox, oy = accentMask(character, spec.Size*spec.Scale)
			}
			if mask == nil {
				continue
			}
			b := mask.Bounds()
			gw := float32(b.Dx()) * invScale
			gh := float32(b.Dy()) * invScale
			snappedAdv := float32(math.Round(float64(line.Advance*spec.Scale))) * invScale
			x := snappedAdv + ox*invScale
			y := oy * invScale
			if i > 0 {
				x += (baseAdvance-gw)*0.5 - ox*invScale
				y = maxFloat32(-line.Ascent, minFloat32(y, -spec.Size*0.75-gh))
			}
			line.Glyphs = append(line.Glyphs, PositionedGlyph{
				Mask: mask, X: x, Y: y, W: gw, H: gh,
				Scale: spec.Scale, Face: source, ID: id,
			})
		}
		line.Advance += maxFloat32(0, baseAdvance)
		priorFace, priorID, priorAdvance = index, ids[0], baseAdvance
		at = end
	}
	if needCarets {
		line.Carets[len(r)] = line.Advance
	}
	ascentSnap := float32(math.Round(float64(line.Ascent*spec.Scale))) * invScale
	for i := range line.Glyphs {
		line.Glyphs[i].Y += ascentSnap
	}
	cost := len(text) + cap(line.Carets)*4 + cap(line.Glyphs)*48 + 96
	if cost <= ctx.layoutLimit {
		entry := &cachedLayout{key: key, line: line, bytes: cost}
		ctx.pushLayoutFront(entry)
		ctx.layouts[key] = entry
		ctx.layoutBytes += cost
		ctx.evictLayouts()
	}
	return line
}

// CaretX returns the logical X offset of rune index at in text, clamped to
// [0, len(runes)].
func (ctx *Context) CaretX(text string, spec Spec, at int) float32 {
	line := ctx.LayoutSharedCarets(text, spec)
	return line.Carets[min(max(0, at), len(line.Carets)-1)]
}

// Measure returns the maximum line width and total height of possibly
// multi-line text for spec.
func (ctx *Context) Measure(text string, spec Spec) (width, height float32) {
	spec = NormalSpec(spec)
	if ctx == nil {
		return 0, spec.Size * 1.2
	}
	text = NormalizeTextBreaks(text)
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	order := ctx.orderedFaces(spec)
	ascent, descent, lineGap := ctx.lineMetricsLocked(spec, order)
	lineH := ascent + descent + lineGap
	if !strings.Contains(text, "\n") {
		if text == "" {
			return 0, lineH
		}
		key := layoutKey{spec: layoutCacheSpec(spec), text: text}
		if entry := ctx.layouts[key]; entry != nil {
			ctx.layoutHits++
			ctx.touchLayout(entry)
			return entry.line.Advance, entry.line.Height()
		}
		return ctx.stepAdvanceLocked(text, spec, order, nil), lineH
	}
	maxWidth, height := float32(0), float32(0)
	for start := 0; ; {
		end := strings.IndexByte(text[start:], '\n')
		var s string
		if end < 0 {
			s = text[start:]
		} else {
			s = text[start : start+end]
		}
		var adv float32
		if s != "" {
			key := layoutKey{spec: layoutCacheSpec(spec), text: s}
			if entry := ctx.layouts[key]; entry != nil {
				ctx.layoutHits++
				ctx.touchLayout(entry)
				adv = entry.line.Advance
			} else {
				adv = ctx.stepAdvanceLocked(s, spec, order, nil)
			}
		}
		maxWidth = maxFloat32(maxWidth, adv)
		height += lineH
		if end < 0 {
			break
		}
		start += end + 1
	}
	return maxWidth, height
}

// Ellipsize truncates text on grapheme boundaries to fit within width, using
// "…" when available in the active face or "..." as fallback.
func (ctx *Context) Ellipsize(text string, width float32, spec Spec) string {
	ellipsis := "…"
	if glyphs := ctx.LayoutShared(ellipsis, spec).Glyphs; len(glyphs) == 0 || glyphs[0].Face < 0 {
		ellipsis = "..."
	}
	return EllipsizeTextWith(text, width, func(s string) float32 { return ctx.Advance(s, spec) }, ellipsis)
}
