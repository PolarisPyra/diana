package unity

import (
	"image"
	"math"
	"sort"
)

// The sprite exporter has to give the same pixels as UnityPy, which does its
// cropping, flipping, masking and triangle copying with Pillow. This file
// ports the parts of Pillow it uses (Crop.c, Paste.c, Geometry.c, Draw.c) for
// the image modes Unity textures decode to.

// pilMode is a Pillow image mode.
type pilMode uint8

const (
	modeRGBA pilMode = iota
	modeRGB
	modeL
	modeLA
)

// pimage is a Pillow-style image: four bytes per pixel whatever the mode, as
// Pillow stores RGB, RGBA and LA. L keeps the grey level in the first three
// bytes. The fourth byte of an RGB or L image is padding and is never shown.
type pimage struct {
	w, h int
	mode pilMode
	pix  []byte
}

func newPImage(mode pilMode, w, h int) *pimage {
	if w < 0 || h < 0 {
		fail("image size %dx%d is negative", w, h)
	}
	return &pimage{w: w, h: h, mode: mode, pix: make([]byte, w*h*4)}
}

func (im *pimage) at(x, y int) []byte { i := (y*im.w + x) * 4; return im.pix[i : i+4 : i+4] }

// NRGBA converts the image like Pillow's convert("RGBA").
func (im *pimage) NRGBA() *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, im.w, im.h))
	copy(out.Pix, im.pix)
	if im.mode == modeRGB || im.mode == modeL {
		for i := 3; i < len(out.Pix); i += 4 {
			out.Pix[i] = 255
		}
	}
	return out
}

// mask1 is a mode "1" image: zero or non-zero per pixel.
type mask1 struct {
	w, h int
	pix  []byte
}

func newMask(w, h int) *mask1 { return &mask1{w: w, h: h, pix: make([]byte, w*h)} }

// roundHalfEven is Python's round() for floats.
func roundHalfEven(v float64) int { return int(math.RoundToEven(v)) }

// crop is Image.crop: the box is rounded half to even, and parts outside
// the image are filled with zero.
func (im *pimage) crop(left, upper, right, lower float64) *pimage {
	if right < left {
		fail("Coordinate 'right' is less than 'left'")
	}
	if lower < upper {
		fail("Coordinate 'lower' is less than 'upper'")
	}
	x0, y0, x1, y1 := roundHalfEven(left), roundHalfEven(upper), roundHalfEven(right), roundHalfEven(lower)
	w, h := max(x1-x0, 0), max(y1-y0, 0)
	out := newPImage(im.mode, w, h)
	out.paste(im, -x0, -y0, nil)
	return out
}

// paste is ImagingPaste with a mode "1" mask (or none): src's top left goes
// to (dx, dy), clipped to the destination.
func (im *pimage) paste(src *pimage, dx, dy int, m *mask1) {
	if m != nil && (m.w != src.w || m.h != src.h) {
		fail("images do not match")
	}
	xsize, ysize := src.w, src.h
	sx0, sy0 := 0, 0
	if dx < 0 {
		xsize += dx
		sx0 = -dx
		dx = 0
	}
	if dx+xsize > im.w {
		xsize = im.w - dx
	}
	if dy < 0 {
		ysize += dy
		sy0 = -dy
		dy = 0
	}
	if dy+ysize > im.h {
		ysize = im.h - dy
	}
	if xsize <= 0 || ysize <= 0 {
		return
	}
	for y := 0; y < ysize; y++ {
		srow := ((sy0+y)*src.w + sx0) * 4
		drow := ((dy+y)*im.w + dx) * 4
		if m == nil {
			copy(im.pix[drow:drow+xsize*4], src.pix[srow:srow+xsize*4])
			continue
		}
		mrow := (sy0+y)*m.w + sx0
		for x := 0; x < xsize; x++ {
			if m.pix[mrow+x] != 0 {
				copy(im.pix[drow+x*4:drow+x*4+4], src.pix[srow+x*4:srow+x*4+4])
			}
		}
	}
}

func (im *pimage) flipTopBottom() *pimage {
	out := newPImage(im.mode, im.w, im.h)
	row := im.w * 4
	for y := 0; y < im.h; y++ {
		copy(out.pix[(im.h-1-y)*row:(im.h-y)*row], im.pix[y*row:(y+1)*row])
	}
	return out
}

func (im *pimage) flipLeftRight() *pimage {
	out := newPImage(im.mode, im.w, im.h)
	for y := 0; y < im.h; y++ {
		for x := 0; x < im.w; x++ {
			copy(out.at(im.w-1-x, y), im.at(x, y))
		}
	}
	return out
}

func (im *pimage) rotate180() *pimage {
	out := newPImage(im.mode, im.w, im.h)
	for y := 0; y < im.h; y++ {
		for x := 0; x < im.w; x++ {
			copy(out.at(im.w-1-x, im.h-1-y), im.at(x, y))
		}
	}
	return out
}

// rotate270 is Transpose.ROTATE_270 (a quarter turn clockwise).
func (im *pimage) rotate270() *pimage {
	out := newPImage(im.mode, im.h, im.w)
	for y := 0; y < im.h; y++ {
		for x := 0; x < im.w; x++ {
			copy(out.at(im.h-1-y, x), im.at(x, y))
		}
	}
	return out
}

// composite is Image.composite(im, zero image, m).
func (im *pimage) compositeOnZero(m *mask1) *pimage {
	out := newPImage(im.mode, im.w, im.h)
	out.paste(im, 0, 0, m)
	return out
}

// putAlpha is Image.putalpha with a mode "1" mask: RGB becomes RGBA and L
// becomes LA, keeping the colour of masked-out pixels.
func (im *pimage) putAlpha(m *mask1) *pimage {
	out := &pimage{w: im.w, h: im.h, mode: im.mode, pix: append([]byte(nil), im.pix...)}
	switch im.mode {
	case modeRGB:
		out.mode = modeRGBA
	case modeL:
		out.mode = modeLA
	}
	for i, v := range m.pix {
		a := byte(0)
		if v != 0 {
			a = 255
		}
		out.pix[i*4+3] = a
	}
	return out
}

// mergeAlpha is Image.merge("RGBA", (*rgb.split()[:3], alpha.split()[0])).
func mergeAlpha(rgb, alpha *pimage) *pimage {
	if rgb.mode == modeL || rgb.mode == modeLA {
		fail("wrong number of bands")
	}
	if rgb.w != alpha.w || rgb.h != alpha.h {
		fail("images do not match")
	}
	out := &pimage{w: rgb.w, h: rgb.h, mode: modeRGBA, pix: append([]byte(nil), rgb.pix...)}
	for i := 0; i < rgb.w*rgb.h; i++ {
		out.pix[i*4+3] = alpha.pix[i*4]
	}
	return out
}

// --- ImageDraw.polygon(xy, fill) on a mode "1" image (Draw.c) ---

type edge struct {
	d                      int
	x0, y0                 int
	xmin, ymin, xmax, ymax int
	dx                     float32
}

func addEdge(x0, y0, x1, y1 int) edge {
	var e edge
	if x0 <= x1 {
		e.xmin, e.xmax = x0, x1
	} else {
		e.xmin, e.xmax = x1, x0
	}
	if y0 <= y1 {
		e.ymin, e.ymax = y0, y1
	} else {
		e.ymin, e.ymax = y1, y0
	}
	if y0 == y1 {
		e.d = 0
		e.dx = 0
	} else {
		e.dx = float32(x1-x0) / float32(y1-y0)
		if y0 == e.ymin {
			e.d = 1
		} else {
			e.d = -1
		}
	}
	e.x0, e.y0 = x0, y0
	return e
}

func roundUp(f float32) int {
	if f >= 0 {
		return int(math.Floor(float64(f + 0.5)))
	}
	return int(-math.Floor(math.Abs(float64(f)) + 0.5))
}

func roundDown(f float32) int {
	if f >= 0 {
		return int(math.Ceil(float64(f - 0.5)))
	}
	return int(-math.Ceil(math.Abs(float64(f)) - 0.5))
}

func (m *mask1) hline(x0, y0, x1 int, ink byte) {
	if y0 < 0 || y0 >= m.h {
		return
	}
	if x0 < 0 {
		x0 = 0
	} else if x0 >= m.w {
		return
	}
	if x1 < 0 {
		return
	} else if x1 >= m.w {
		x1 = m.w - 1
	}
	for x := x0; x <= x1; x++ {
		m.pix[y0*m.w+x] = ink
	}
}

// polygon is ImageDraw.polygon(xy, fill=ink): the float coordinates are
// truncated to int as _imaging.c does, then filled by ImagingDrawPolygon.
func (m *mask1) polygon(pts [][2]float64, ink byte) {
	count := len(pts)
	if count == 0 {
		return
	}
	xy := make([]int, count*2)
	for i, p := range pts {
		xy[i*2] = int(p[0])
		xy[i*2+1] = int(p[1])
	}
	e := make([]edge, 0, count)
	i := 0
	for i = 0; i < count-1; i++ {
		x0, y0 := xy[i*2], xy[i*2+1]
		x1, y1 := xy[i*2+2], xy[i*2+3]
		if y0 == y1 && i != 0 && y0 == xy[i*2-1] {
			last := &e[len(e)-1]
			if x1 > x0 && x0 > xy[i*2-2] {
				last.xmax = x1
				continue
			} else if x1 < x0 && x0 < xy[i*2-2] {
				last.xmin = x1
				continue
			}
		}
		e = append(e, addEdge(x0, y0, x1, y1))
	}
	if xy[i*2] != xy[0] || xy[i*2+1] != xy[1] {
		e = append(e, addEdge(xy[i*2], xy[i*2+1], xy[0], xy[1]))
	}
	m.polygonGeneric(e, ink)
}

func (m *mask1) polygonGeneric(e []edge, ink byte) {
	n := len(e)
	if n <= 0 {
		return
	}
	ymin, ymax := m.h-1, 0
	var table []*edge
	for i := range e {
		if ymin > e[i].ymin {
			ymin = e[i].ymin
		}
		if ymax < e[i].ymax {
			ymax = e[i].ymax
		}
		if e[i].ymin == e[i].ymax {
			m.hline(e[i].xmin, e[i].ymin, e[i].xmax, ink)
			continue
		}
		table = append(table, &e[i])
	}
	if ymin < 0 {
		ymin = 0
	}
	if ymax > m.h {
		ymax = m.h
	}
	xx := make([]float32, len(table)*2)
	// float32(...) around the product stops the compiler fusing a multiply-add,
	// which C does not do here.
	at := func(ed *edge, y int) float32 { return float32(float32(y-ed.y0)*ed.dx) + float32(ed.x0) }
	for ; ymin <= ymax; ymin++ {
		j := 0
		for i, cur := range table {
			if ymin < cur.ymin || ymin > cur.ymax {
				continue
			}
			xx[j] = at(cur, ymin)
			j++
			if ymin == cur.ymax && ymin < ymax {
				xx[j] = xx[j-1]
				j++
			} else if cur.dx != 0 && j%2 == 1 && float32(math.Round(float64(xx[j-1]))) == xx[j-1] {
				for k := 0; k < i; k++ {
					other := table[k]
					if (cur.dx > 0 && other.dx <= 0) || (cur.dx < 0 && other.dx >= 0) {
						continue
					}
					if xx[j-1] == at(other, ymin) {
						offset := 1
						if ymin == ymax {
							offset = -1
						}
						adj := at(cur, ymin+offset)
						adjOther := at(other, ymin+offset)
						if ymin == cur.ymax {
							if cur.dx > 0 {
								xx[k] = float32(math.Max(float64(adj), float64(adjOther)) + 1)
							} else {
								xx[k] = float32(math.Min(float64(adj), float64(adjOther)) - 1)
							}
						} else {
							if cur.dx > 0 {
								xx[k] = float32(math.Min(float64(adj), float64(adjOther)))
							} else {
								xx[k] = float32(math.Max(float64(adj), float64(adjOther)) + 1)
							}
						}
						break
					}
				}
			}
		}
		s := xx[:j]
		sort.Slice(s, func(a, b int) bool { return s[a] < s[b] })
		for i := 1; i < j; i += 2 {
			m.hline(roundUp(xx[i-1]), ymin, roundDown(xx[i]), ink)
		}
	}
}

// --- Image.transform(size, AFFINE, a, NEAREST, fill=1) (Geometry.c) ---

func coord(v float64) int {
	if v < 0 {
		return -1
	}
	return int(v)
}

func floorInt(v float64) int {
	if v < 0 {
		return int(math.Floor(v))
	}
	return int(v)
}

func checkFixed(a *[6]float64, x, y int) bool {
	return math.Abs(float64(float64(x)*a[0])+float64(float64(y)*a[1])+a[2]) < 32768.0 &&
		math.Abs(float64(float64(x)*a[3])+float64(float64(y)*a[4])+a[5]) < 32768.0
}

// transformAffine maps each output pixel (x, y) to the input pixel at
// (a0*x + a1*y + a2, a3*x + a4*y + a5), nearest neighbour; pixels outside the
// input stay zero.
func (im *pimage) transformAffine(w, h int, a [6]float64) *pimage {
	out := newPImage(im.mode, w, h)
	x0, y0, x1, y1 := 0, 0, w, h
	if a[1] == 0 && a[3] == 0 {
		// ImagingScaleAffine
		xintab := make([]int, w)
		xo := a[2] + float64(a[0]*0.5)
		yo := a[5] + float64(a[4]*0.5)
		xmin, xmax := x1, x0
		for x := x0; x < x1; x++ {
			xin := coord(xo)
			if xin >= 0 && xin < im.w {
				xmax = x + 1
				if x < xmin {
					xmin = x
				}
				xintab[x] = xin
			}
			xo += a[0]
		}
		for y := y0; y < y1; y++ {
			yi := coord(yo)
			if yi >= 0 && yi < im.h {
				for x := xmin; x < xmax; x++ {
					copy(out.at(x, y), im.at(xintab[x], yi))
				}
			}
			yo += a[4]
		}
		return out
	}
	if checkFixed(&a, 0, 0) && checkFixed(&a, x1-x0, y1-y0) && checkFixed(&a, 0, y1-y0) && checkFixed(&a, x1-x0, 0) {
		fix := func(v float64) int32 { return int32(floorInt(float64(v*65536.0) + 0.5)) }
		a0, a1, a3, a4 := fix(a[0]), fix(a[1]), fix(a[3]), fix(a[4])
		a2 := fix(a[2] + float64(a[0]*0.5) + float64(a[1]*0.5))
		a5 := fix(a[5] + float64(a[3]*0.5) + float64(a[4]*0.5))
		for y := y0; y < y1; y++ {
			xx, yy := a2, a5
			for x := x0; x < x1; x++ {
				xin := int(xx >> 16)
				if xin >= 0 && xin < im.w {
					yin := int(yy >> 16)
					if yin >= 0 && yin < im.h {
						copy(out.at(x, y), im.at(xin, yin))
					}
				}
				xx += a0
				yy += a3
			}
			a2 += a1
			a5 += a4
		}
		return out
	}
	xo := a[2] + float64(a[1]*0.5) + float64(a[0]*0.5)
	yo := a[5] + float64(a[4]*0.5) + float64(a[3]*0.5)
	for y := y0; y < y1; y++ {
		xx, yy := xo, yo
		for x := x0; x < x1; x++ {
			xin := coord(xx)
			if xin >= 0 && xin < im.w {
				yin := coord(yy)
				if yin >= 0 && yin < im.h {
					copy(out.at(x, y), im.at(xin, yin))
				}
			}
			xx += a[0]
			yy += a[3]
		}
		xo += a[1]
		yo += a[4]
	}
	return out
}
