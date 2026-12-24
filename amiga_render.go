package ansimate

import (
	_ "embed"
	"image"
	"image/color"
	"image/draw"
)

//go:embed font_topaz_8x8.bin
var fontTopaz8x8 []byte

const (
	amigaGlyphW = 8
	amigaGlyphH = 8
	amigaCols   = 80
	amigaHeight = 400

	asciiVT  = 0x0b
	amigaIND = 0x84
	amigaNEL = 0x85
	amigaRI  = 0x8d

	paramBase       = 10
	sgrItalic       = 3
	sgrUnderline    = 4
	sgrConceal      = 8
	sgrItalicOff    = 23
	sgrUnderlineOff = 24
	sgrConcealOff   = 28
)

type amigaRenderer struct {
	img      *image.NRGBA
	pal      [16]color.NRGBA
	px       int
	py       int
	left     int
	top      int
	maxCols  int
	savedX   int
	savedY   int
	fg       byte
	bg       byte
	bold     bool
	italic   bool
	under    bool
	reverse  bool
	conceal  bool
	state    parserState
	params   []int
	curParam int
	hasParam bool
}

// renderAmigaFrame draws an Amiga console banner to a pixel image.
func renderAmigaFrame(data []byte, pal [16]color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, amigaCols*amigaGlyphW, amigaHeight))
	r := &amigaRenderer{
		img:     img,
		pal:     pal,
		maxCols: amigaCols,
		fg:      defaultFG,
		bg:      defaultBG,
		params:  make([]int, 0, brightOffset),
	}
	r.clear()
	for _, b := range data {
		r.feed(b)
	}

	return doubleHeight(img)
}

// doubleHeight doubles every scanline vertically to match Amiga high-res 1:2 pixel proportions.
func doubleHeight(src *image.NRGBA) *image.NRGBA {
	w := src.Bounds().Dx()
	h := src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h*2))
	for y := range h {
		row := src.Pix[y*src.Stride : y*src.Stride+w*4]
		copy(dst.Pix[(y*2)*dst.Stride:], row)
		copy(dst.Pix[(y*2+1)*dst.Stride:], row)
	}
	return dst
}

func (r *amigaRenderer) clear() {
	draw.Draw(r.img, r.img.Bounds(), &image.Uniform{C: r.pal[r.bg&maxColorIdx]}, image.Point{}, draw.Src)
	r.left = 0
	r.top = 0
	r.px = 0
	r.py = 0
}

func (r *amigaRenderer) fillRect(x0, y0, x1, y1 int) {
	rect := image.Rect(x0, y0, x1, y1).Intersect(r.img.Bounds())
	if rect.Empty() {
		return
	}
	draw.Draw(r.img, rect, &image.Uniform{C: r.pal[r.bg&maxColorIdx]}, image.Point{}, draw.Src)
}

func (r *amigaRenderer) feed(b byte) {
	switch r.state {
	case stateNormal:
		r.feedNormal(b)
	case stateEscape:
		if b == '[' {
			r.state = stateCSI
			r.params = r.params[:0]
			r.curParam = 0
			r.hasParam = false
		} else {
			r.state = stateNormal
		}
	case stateCSI, stateCSIPrivate:
		r.feedCSI(b)
	}
}

func (r *amigaRenderer) feedNormal(b byte) {
	if b == asciiNUL || b == asciiEOF {
		return
	}
	if r.feedControl(b) {
		return
	}
	r.drawGlyph(b)
}

func (r *amigaRenderer) feedControl(b byte) bool {
	switch b {
	case asciiESC:
		r.state = stateEscape
	case asciiCSI:
		r.startCSI()
	case asciiFF:
		r.clear()
	case asciiCR:
		r.px = r.left
	case asciiLF, amigaIND, amigaNEL:
		r.lineFeed()
	case asciiVT, amigaRI:
		r.py = max(r.top, r.py-amigaGlyphH)
	case asciiBS:
		r.px = max(0, r.px-amigaGlyphW)
	case asciiTAB:
		col := r.px / amigaGlyphW
		r.px = (col/tabStop + 1) * tabStop * amigaGlyphW
	default:
		return false
	}

	return true
}

func (r *amigaRenderer) startCSI() {
	r.state = stateCSI
	r.params = r.params[:0]
	r.curParam = 0
	r.hasParam = false
}

func (r *amigaRenderer) feedCSI(b byte) {
	switch {
	case b >= '0' && b <= '9':
		r.curParam = r.curParam*paramBase + int(b-'0')
		r.hasParam = true
	case b == ';':
		r.params = append(r.params, r.curParam)
		r.curParam = 0
		r.hasParam = false
	case b == '?' || b == ' ':
		return
	case b >= 0x40 && b <= 0x7e:
		r.finishCSI(b)
	default:
		r.state = stateNormal
	}
}

func (r *amigaRenderer) finishCSI(b byte) {
	if r.hasParam || len(r.params) > 0 {
		r.params = append(r.params, r.curParam)
	}
	r.dispatch(b)
	r.state = stateNormal
}

func (r *amigaRenderer) dispatch(cmd byte) {
	if r.dispatchCursor(cmd) || r.dispatchEdit(cmd) {
		return
	}
	switch cmd {
	case 'm':
		r.applySGR()
	case 's':
		r.savedX = r.px
		r.savedY = r.py
	case 'u':
		r.restoreCursorOrCols()
	case 'x':
		r.left = r.firstParamOrZero()
		r.px = r.left
	case 'y':
		r.top = r.firstParamOrZero()
		r.py = r.top
	case 't', 'p':
		return
	}
}

func (r *amigaRenderer) firstParamOrZero() int {
	if len(r.params) > 0 {
		return max(0, r.params[0])
	}

	return 0
}

func (r *amigaRenderer) dispatchCursor(cmd byte) bool {
	switch cmd {
	case 'A':
		r.py = max(0, r.py-r.step()*amigaGlyphH)
	case 'B':
		r.py += r.step() * amigaGlyphH
	case 'C':
		r.px += r.step() * amigaGlyphW
	case 'D':
		r.px = max(0, r.px-r.step()*amigaGlyphW)
	case 'E':
		r.py += r.step() * amigaGlyphH
		r.px = r.left
	case 'F':
		r.py = max(0, r.py-r.step()*amigaGlyphH)
		r.px = r.left
	case 'H', 'f':
		r.setCursorPos()
	default:
		return false
	}

	return true
}

func (r *amigaRenderer) setCursorPos() {
	row := 1
	col := 1
	if len(r.params) > 0 && r.params[0] > 0 {
		row = r.params[0]
	}
	if len(r.params) > 1 && r.params[1] > 0 {
		col = r.params[1]
	}
	r.py = r.top + (row-1)*amigaGlyphH
	r.px = r.left + (col-1)*amigaGlyphW
}

func (r *amigaRenderer) restoreCursorOrCols() {
	if len(r.params) == 0 {
		r.px = r.savedX
		r.py = r.savedY

		return
	}
	if r.params[0] > 0 {
		r.maxCols = r.params[0]
	}
}

func (r *amigaRenderer) dispatchEdit(cmd byte) bool {
	switch cmd {
	case 'J':
		r.eraseDisplay()
	case 'K':
		r.eraseLine()
	case 'S':
		r.scrollUp(r.step() * amigaGlyphH)
	case 'T':
		r.scrollDown(r.step() * amigaGlyphH)
	case 'L':
		r.insertLines(r.step())
	case 'M':
		r.deleteLines(r.step())
	case '@':
		r.insertChars(r.step())
	case 'P':
		r.deleteChars(r.step())
	default:
		return false
	}

	return true
}

func (r *amigaRenderer) lineFeed() {
	r.py += amigaGlyphH
	r.px = r.left
	if r.py+amigaGlyphH > r.img.Bounds().Dy() {
		r.scrollUp(amigaGlyphH)
		r.py = r.img.Bounds().Dy() - amigaGlyphH
	}
}

func (r *amigaRenderer) scrollUp(pixels int) {
	b := r.img.Bounds()
	if pixels <= 0 {
		return
	}
	if pixels >= b.Dy() {
		r.clear()

		return
	}
	copy(r.img.Pix, r.img.Pix[pixels*r.img.Stride:])
	r.fillRect(0, b.Dy()-pixels, b.Dx(), b.Dy())
}

func (r *amigaRenderer) scrollDown(pixels int) {
	b := r.img.Bounds()
	if pixels <= 0 {
		return
	}
	if pixels >= b.Dy() {
		r.clear()

		return
	}
	copy(r.img.Pix[pixels*r.img.Stride:], r.img.Pix[:(b.Dy()-pixels)*r.img.Stride])
	r.fillRect(0, 0, b.Dx(), pixels)
}

func (r *amigaRenderer) insertLines(n int) {
	b := r.img.Bounds()
	shift := n * amigaGlyphH
	y0 := max(0, r.py)
	if y0 >= b.Dy() || shift <= 0 {
		return
	}
	if y0+shift < b.Dy() {
		dstStart := (y0 + shift) * r.img.Stride
		srcStart := y0 * r.img.Stride
		srcEnd := (b.Dy() - shift) * r.img.Stride
		copy(r.img.Pix[dstStart:], r.img.Pix[srcStart:srcEnd])
	}
	r.fillRect(0, y0, b.Dx(), min(b.Dy(), y0+shift))
}

func (r *amigaRenderer) deleteLines(n int) {
	b := r.img.Bounds()
	shift := n * amigaGlyphH
	y0 := max(0, r.py)
	if y0 >= b.Dy() || shift <= 0 {
		return
	}
	if y0+shift < b.Dy() {
		dstStart := y0 * r.img.Stride
		srcStart := (y0 + shift) * r.img.Stride
		copy(r.img.Pix[dstStart:], r.img.Pix[srcStart:])
	}
	r.fillRect(0, max(y0, b.Dy()-shift), b.Dx(), b.Dy())
}

func (r *amigaRenderer) insertChars(n int) {
	b := r.img.Bounds()
	shift := n * amigaGlyphW * bytesPerPixel
	xByte := max(0, r.px) * bytesPerPixel
	rowBytes := b.Dx() * bytesPerPixel
	if xByte >= rowBytes || shift <= 0 {
		return
	}
	for y := r.py; y < r.py+amigaGlyphH && y < b.Dy(); y++ {
		if y < 0 {
			continue
		}
		row := r.img.Pix[y*r.img.Stride : y*r.img.Stride+rowBytes]
		if xByte+shift < rowBytes {
			copy(row[xByte+shift:], row[xByte:rowBytes-shift])
		}
	}
	r.fillRect(r.px, r.py, min(b.Dx(), r.px+n*amigaGlyphW), r.py+amigaGlyphH)
}

func (r *amigaRenderer) deleteChars(n int) {
	b := r.img.Bounds()
	shift := n * amigaGlyphW * bytesPerPixel
	xByte := max(0, r.px) * bytesPerPixel
	rowBytes := b.Dx() * bytesPerPixel
	if xByte >= rowBytes || shift <= 0 {
		return
	}
	for y := r.py; y < r.py+amigaGlyphH && y < b.Dy(); y++ {
		if y < 0 {
			continue
		}
		row := r.img.Pix[y*r.img.Stride : y*r.img.Stride+rowBytes]
		if xByte+shift < rowBytes {
			copy(row[xByte:], row[xByte+shift:])
		}
	}
	r.fillRect(max(r.px, b.Dx()-n*amigaGlyphW), r.py, b.Dx(), r.py+amigaGlyphH)
}

func (r *amigaRenderer) eraseDisplay() {
	b := r.img.Bounds()
	mode := 0
	if len(r.params) > 0 {
		mode = r.params[0]
	}
	switch mode {
	case eraseToEnd:
		r.fillRect(r.px, r.py, b.Dx(), r.py+amigaGlyphH)
		r.fillRect(0, r.py+amigaGlyphH, b.Dx(), b.Dy())
	case eraseToStart:
		r.fillRect(0, 0, b.Dx(), r.py)
		r.fillRect(0, r.py, r.px+amigaGlyphW, r.py+amigaGlyphH)
	case eraseAll:
		r.clear()
	}
}

func (r *amigaRenderer) eraseLine() {
	b := r.img.Bounds()
	mode := 0
	if len(r.params) > 0 {
		mode = r.params[0]
	}
	switch mode {
	case eraseToEnd:
		r.fillRect(r.px, r.py, b.Dx(), r.py+amigaGlyphH)
	case eraseToStart:
		r.fillRect(0, r.py, r.px+amigaGlyphW, r.py+amigaGlyphH)
	case eraseAll:
		r.fillRect(0, r.py, b.Dx(), r.py+amigaGlyphH)
	}
}

func (r *amigaRenderer) step() int {
	if len(r.params) > 0 && r.params[0] > 0 {
		return r.params[0]
	}

	return 1
}

func (r *amigaRenderer) applySGR() {
	if len(r.params) == 0 {
		r.resetAttrs()

		return
	}
	for _, p := range r.params {
		if r.applySGRStyle(p) || r.applySGRMode(p) {
			continue
		}
		r.applySGRFG(p)
		r.applySGRBG(p)
	}
}

func (r *amigaRenderer) applySGRStyle(p int) bool {
	switch p {
	case sgrReset:
		r.resetAttrs()
	case sgrBold:
		r.bold = true
	case sgrBoldOff:
		r.bold = false
	case sgrItalic:
		r.italic = true
	case sgrItalicOff:
		r.italic = false
	case sgrUnderline:
		r.under = true
	case sgrUnderlineOff:
		r.under = false
	default:
		return false
	}

	return true
}

func (r *amigaRenderer) applySGRMode(p int) bool {
	switch p {
	case sgrReverse:
		r.reverse = true
	case sgrReverseOff:
		r.reverse = false
	case sgrConceal:
		r.conceal = true
	case sgrConcealOff:
		r.conceal = false
	default:
		return false
	}

	return true
}

func (r *amigaRenderer) applySGRFG(p int) {
	switch {
	case p >= sgrFGStart && p <= sgrFGEnd:
		r.fg = byte(p - sgrFGStart)
	case p == sgrFGDefault:
		r.fg = defaultFG
	case p >= sgrHiFGStart && p <= sgrHiFGEnd:
		r.fg = byte(p - sgrHiFGStart + brightOffset)
	}
}

func (r *amigaRenderer) applySGRBG(p int) {
	switch {
	case p >= sgrBGStart && p <= sgrBGEnd:
		r.bg = byte(p - sgrBGStart)
	case p == sgrBGDefault:
		r.bg = defaultBG
	case p >= sgrHiBGStart && p <= sgrHiBGEnd:
		r.bg = byte(p - sgrHiBGStart + brightOffset)
	}
}

func (r *amigaRenderer) resetAttrs() {
	r.bold = false
	r.italic = false
	r.under = false
	r.reverse = false
	r.conceal = false
	r.fg = defaultFG
	r.bg = defaultBG
}

func (r *amigaRenderer) glyphColors() (color.NRGBA, color.NRGBA) {
	fgIdx := r.fg
	if r.bold && fgIdx < brightOffset {
		fgIdx += brightOffset
	}
	bgIdx := r.bg
	if r.reverse {
		fgIdx, bgIdx = bgIdx, fgIdx
	}
	if r.conceal {
		fgIdx = bgIdx
	}

	return r.pal[fgIdx&maxColorIdx], r.pal[bgIdx&maxColorIdx]
}

func (r *amigaRenderer) drawGlyph(b byte) {
	fg, bg := r.glyphColors()
	bounds := r.img.Bounds()
	offset := int(b) * cgaGlyphL
	glyph := fontTopaz8x8[offset : offset+cgaGlyphL]
	for y := range amigaGlyphH {
		iy := r.py + y
		if iy < 0 || iy >= bounds.Dy() {
			continue
		}
		r.drawGlyphRow(iy, y, glyph[y], bounds.Dx(), fg, bg)
	}
	r.px += amigaGlyphW
	if r.px >= bounds.Dx() {
		r.lineFeed()
	}
}

func (r *amigaRenderer) drawGlyphRow(iy, y int, bits byte, width int, fg, bg color.NRGBA) {
	rowOff := iy * r.img.Stride
	slant := 0
	if r.italic && y < amigaGlyphH/2 {
		slant = 1
	}
	for x := range amigaGlyphW {
		ix := r.px + x + slant
		if ix < 0 || ix >= width {
			continue
		}
		on := bits&(bitHigh>>uint(x)) != 0 || (r.under && y == amigaGlyphH-1)
		col := bg
		if on {
			col = fg
		}
		pix := rowOff + ix*bytesPerPixel
		r.img.Pix[pix+offsetR] = col.R
		r.img.Pix[pix+offsetG] = col.G
		r.img.Pix[pix+offsetB] = col.B
		r.img.Pix[pix+offsetA] = col.A
	}
}
