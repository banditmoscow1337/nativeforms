package android

import (
	"encoding/binary"
	"image"
	"math"
	"sync"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"
)

const (
	shapedTextMagic      uint32 = 0x4E465354 // "NFST"
	shapedTextHeaderSize        = 28
	shaperMaxEntries            = 512
	shaperMaxBytes              = 4 << 20
	shaperMaxMaskWidth          = 65536
	shaperMaxMaskHeight         = 2048
	shaperMaxMaskPixels         = 4 << 20
)

type shapeKey struct {
	text        string
	size, scale float32
}

type shapeCacheEntry struct {
	key        shapeKey
	value      font.ShapedText
	cost       int
	prev, next *shapeCacheEntry
}

// androidTextShaper implements [font.ScaledTextShaper] on top of Android's
// Kotlin StaticLayout + Bitmap pipeline with an LRU cache matching the
// macOS CoreText shaper (512 entries / 4 MiB).
type androidTextShaper struct {
	host       HostCallbacks
	mu         sync.Mutex
	cache      map[shapeKey]*shapeCacheEntry
	head, tail *shapeCacheEntry
	bytes      int
}

var _ font.ScaledTextShaper = (*androidTextShaper)(nil)

// NewTextShaper returns a [font.ScaledTextShaper] backed by host.ShapeText
// with a 4 MiB / 512-entry LRU cache.
func NewTextShaper(host HostCallbacks) font.ScaledTextShaper {
	return &androidTextShaper{
		host:  host,
		cache: make(map[shapeKey]*shapeCacheEntry),
	}
}

// EnableTextShaper installs an Android [font.ScaledTextShaper] backed by host
// as the global font text shaper. Passing nil clears the active shaper.
func EnableTextShaper(host HostCallbacks) {
	if host == nil {
		font.SetTextShaper(nil)
		return
	}
	font.SetTextShaper(NewTextShaper(host))
}

func (s *androidTextShaper) touchEntryLocked(e *shapeCacheEntry) {
	if s.head == e {
		return
	}
	if e.prev != nil {
		e.prev.next = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else if s.tail == e {
		s.tail = e.prev
	}
	e.prev = nil
	e.next = s.head
	if s.head != nil {
		s.head.prev = e
	} else {
		s.tail = e
	}
	s.head = e
}

func (s *androidTextShaper) evictLocked(incomingCost int) {
	for s.tail != nil && (len(s.cache) >= shaperMaxEntries || s.bytes+incomingCost > shaperMaxBytes) {
		victim := s.tail
		s.tail = victim.prev
		if s.tail != nil {
			s.tail.next = nil
		} else {
			s.head = nil
		}
		victim.prev, victim.next = nil, nil
		s.bytes -= victim.cost
		delete(s.cache, victim.key)
	}
}

func (s *androidTextShaper) Shape(text string, fontSize float32) (font.ShapedText, bool) {
	return s.ShapeAtScale(text, fontSize, 1)
}

func (s *androidTextShaper) ShapeAtScale(text string, fontSize, pixelScale float32) (font.ShapedText, bool) {
	if s == nil || s.host == nil {
		return font.ShapedText{}, false
	}
	if fontSize <= 0 || fontSize > 512 || !(pixelScale > 0 && pixelScale <= 8) || len(text) > 64<<10 || !utf8.ValidString(text) {
		return font.ShapedText{}, false
	}
	if text == "" {
		return font.ShapedText{Carets: []float32{0}}, true
	}

	key := shapeKey{text: text, size: fontSize, scale: pixelScale}
	s.mu.Lock()
	if entry, ok := s.cache[key]; ok {
		s.touchEntryLocked(entry)
		val := entry.value
		s.mu.Unlock()
		return val, true
	}
	s.mu.Unlock()

	raw := s.host.ShapeText(text, fontSize, pixelScale)
	result, ok := decodeShapedText(raw, utf8.RuneCountInString(text))
	if !ok {
		return font.ShapedText{}, false
	}

	cost := len(text) + len(result.Carets)*4
	if result.Mask != nil {
		cost += len(result.Mask.Pix)
	}

	s.mu.Lock()
	if existing, exists := s.cache[key]; exists {
		s.touchEntryLocked(existing)
		val := existing.value
		s.mu.Unlock()
		return val, true
	}
	s.evictLocked(cost)
	entry := &shapeCacheEntry{key: key, value: result, cost: cost}
	s.cache[key] = entry
	s.touchEntryLocked(entry)
	s.bytes += cost
	s.mu.Unlock()

	return result, true
}

func (s *androidTextShaper) cacheStats() (entries, totalBytes int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.cache), s.bytes
}

func decodeShapedText(buf []byte, runeCount int) (font.ShapedText, bool) {
	if len(buf) < shapedTextHeaderSize {
		return font.ShapedText{}, false
	}
	if binary.LittleEndian.Uint32(buf[0:4]) != shapedTextMagic {
		return font.ShapedText{}, false
	}
	advance := math.Float32frombits(binary.LittleEndian.Uint32(buf[4:8]))
	offsetX := math.Float32frombits(binary.LittleEndian.Uint32(buf[8:12]))
	offsetY := math.Float32frombits(binary.LittleEndian.Uint32(buf[12:16]))
	caretCount := int(binary.LittleEndian.Uint32(buf[16:20]))
	maskW := int(binary.LittleEndian.Uint32(buf[20:24]))
	maskH := int(binary.LittleEndian.Uint32(buf[24:28]))

	if math.IsNaN(float64(advance)) || math.IsInf(float64(advance), 0) || advance < 0 {
		return font.ShapedText{}, false
	}
	if math.IsNaN(float64(offsetX)) || math.IsInf(float64(offsetX), 0) ||
		math.IsNaN(float64(offsetY)) || math.IsInf(float64(offsetY), 0) {
		return font.ShapedText{}, false
	}
	if caretCount != runeCount+1 {
		return font.ShapedText{}, false
	}
	if maskW < 0 || maskH < 0 || maskW > shaperMaxMaskWidth || maskH > shaperMaxMaskHeight {
		return font.ShapedText{}, false
	}
	pixelCount := int64(maskW) * int64(maskH)
	if pixelCount > shaperMaxMaskPixels {
		return font.ShapedText{}, false
	}
	caretsBytes := int64(caretCount) * 4
	expectedLen := int64(shapedTextHeaderSize) + caretsBytes + pixelCount
	if int64(len(buf)) != expectedLen {
		return font.ShapedText{}, false
	}

	carets := make([]float32, caretCount)
	off := shapedTextHeaderSize
	for i := 0; i < caretCount; i++ {
		c := math.Float32frombits(binary.LittleEndian.Uint32(buf[off : off+4]))
		if math.IsNaN(float64(c)) || math.IsInf(float64(c), 0) {
			return font.ShapedText{}, false
		}
		carets[i] = c
		off += 4
	}

	var mask *image.Alpha
	if maskW > 0 && maskH > 0 {
		mask = image.NewAlpha(image.Rect(0, 0, maskW, maskH))
		copy(mask.Pix, buf[off:off+int(pixelCount)])
	}

	return font.ShapedText{
		Advance: advance,
		Mask:    mask,
		OffsetX: offsetX,
		OffsetY: offsetY,
		Carets:  carets,
	}, true
}

func encodeShapedText(advance, offsetX, offsetY float32, carets []float32, maskW, maskH int, alpha []byte) []byte {
	pixelCount := maskW * maskH
	buf := make([]byte, shapedTextHeaderSize+len(carets)*4+pixelCount)
	binary.LittleEndian.PutUint32(buf[0:4], shapedTextMagic)
	binary.LittleEndian.PutUint32(buf[4:8], math.Float32bits(advance))
	binary.LittleEndian.PutUint32(buf[8:12], math.Float32bits(offsetX))
	binary.LittleEndian.PutUint32(buf[12:16], math.Float32bits(offsetY))
	binary.LittleEndian.PutUint32(buf[16:20], uint32(len(carets)))
	binary.LittleEndian.PutUint32(buf[20:24], uint32(maskW))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(maskH))
	off := shapedTextHeaderSize
	for _, c := range carets {
		binary.LittleEndian.PutUint32(buf[off:off+4], math.Float32bits(c))
		off += 4
	}
	if pixelCount > 0 && len(alpha) >= pixelCount {
		copy(buf[off:], alpha[:pixelCount])
	}
	return buf
}
