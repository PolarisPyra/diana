package imgcodec

import (
	"encoding/binary"
	"errors"
	"image"
	"math/bits"
	"sort"
)

// EncodeWebP writes img as a lossless WebP (VP8L) file. Pillow's lossy
// quality=85 encoder has no stdlib equivalent; this encoder uses the
// subtract-green transform, backward references to the pixel on the left
// and the pixel above, and Huffman codes built from the image histograms.
func EncodeWebP(img *image.NRGBA) ([]byte, error) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w < 1 || h < 1 || w > 16384 || h > 16384 {
		return nil, errors.New("invalid image size for WebP")
	}
	argb := make([]uint32, w*h)
	alphaUsed := false
	for y := 0; y < h; y++ {
		row := img.Pix[(y)*img.Stride:]
		for x := 0; x < w; x++ {
			p := row[x*4:]
			r, g, b, a := uint32(p[0]), uint32(p[1]), uint32(p[2]), uint32(p[3])
			if a != 255 {
				alphaUsed = true
			}
			// Subtract green.
			r = (r - g) & 0xff
			b = (b - g) & 0xff
			argb[y*w+x] = a<<24 | r<<16 | g<<8 | b
		}
	}

	// Greedy backward references (distance codes 1 = above, 2 = left).
	type token struct {
		length int // 0 = literal
		code   int // plane code
		px     uint32
	}
	var toks []token
	const maxLen = 4096
	for i := 0; i < len(argb); {
		bestLen, bestCode := 0, 0
		if i >= 1 {
			n := 0
			for i+n < len(argb) && n < maxLen && argb[i+n] == argb[i+n-1] {
				n++
			}
			bestLen, bestCode = n, 2
		}
		if i >= w {
			n := 0
			for i+n < len(argb) && n < maxLen && argb[i+n] == argb[i+n-w] {
				n++
			}
			if n > bestLen {
				bestLen, bestCode = n, 1
			}
		}
		if bestLen >= 3 {
			toks = append(toks, token{length: bestLen, code: bestCode})
			i += bestLen
		} else {
			toks = append(toks, token{px: argb[i]})
			i++
		}
	}

	green := make([]uint32, 256+24)
	red := make([]uint32, 256)
	blue := make([]uint32, 256)
	alpha := make([]uint32, 256)
	dist := make([]uint32, 40)
	for _, t := range toks {
		if t.length == 0 {
			green[(t.px>>8)&0xff]++
			red[(t.px>>16)&0xff]++
			blue[t.px&0xff]++
			alpha[t.px>>24]++
		} else {
			c, _, _ := prefixEncode(t.length)
			green[256+c]++
			c, _, _ = prefixEncode(t.code)
			dist[c]++
		}
	}

	bw := &bitWriter{}
	bw.write(0x2f, 8)
	bw.write(uint32(w-1), 14)
	bw.write(uint32(h-1), 14)
	if alphaUsed {
		bw.write(1, 1)
	} else {
		bw.write(0, 1)
	}
	bw.write(0, 3) // version
	bw.write(1, 1) // transform present
	bw.write(2, 2) // SUBTRACT_GREEN
	bw.write(0, 1) // no more transforms
	bw.write(0, 1) // no color cache
	bw.write(0, 1) // no meta prefix codes
	hg := writePrefixCode(bw, green)
	hr := writePrefixCode(bw, red)
	hb := writePrefixCode(bw, blue)
	ha := writePrefixCode(bw, alpha)
	hd := writePrefixCode(bw, dist)
	for _, t := range toks {
		if t.length == 0 {
			hg.put(bw, int((t.px>>8)&0xff))
			hr.put(bw, int((t.px>>16)&0xff))
			hb.put(bw, int(t.px&0xff))
			ha.put(bw, int(t.px>>24))
			continue
		}
		c, nb, extra := prefixEncode(t.length)
		hg.put(bw, 256+c)
		bw.write(extra, nb)
		c, nb, extra = prefixEncode(t.code)
		hd.put(bw, c)
		bw.write(extra, nb)
	}
	data := bw.bytes()

	out := make([]byte, 0, 20+len(data)+1)
	chunk := len(data)
	padded := chunk + chunk&1
	out = append(out, "RIFF"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(4+8+padded))
	out = append(out, "WEBPVP8L"...)
	out = binary.LittleEndian.AppendUint32(out, uint32(chunk))
	out = append(out, data...)
	if chunk&1 == 1 {
		out = append(out, 0)
	}
	return out, nil
}

// prefixEncode splits a length or distance code value (>= 1) into a prefix
// symbol and extra bits (VP8L "LZ77 prefix coding").
func prefixEncode(v int) (code int, nbits uint, extra uint32) {
	v--
	if v < 4 {
		return v, 0, 0
	}
	hi := bits.Len(uint(v)) - 1
	second := (v >> (hi - 1)) & 1
	nbits = uint(hi - 1)
	return 2*hi + second, nbits, uint32(v) & (1<<nbits - 1)
}

type bitWriter struct {
	buf []byte
	acc uint64
	n   uint
}

func (w *bitWriter) write(v uint32, n uint) {
	w.acc |= uint64(v&(1<<n-1)) << w.n
	w.n += n
	for w.n >= 8 {
		w.buf = append(w.buf, byte(w.acc))
		w.acc >>= 8
		w.n -= 8
	}
}

func (w *bitWriter) bytes() []byte {
	if w.n > 0 {
		w.buf = append(w.buf, byte(w.acc))
		w.acc, w.n = 0, 0
	}
	return w.buf
}

// huffCode is a canonical prefix code; a code with a single symbol takes
// no bits (as libwebp decodes it).
type huffCode struct {
	lengths []uint8
	codes   []uint32 // bit-reversed for LSB-first writing
	single  bool
}

func (h *huffCode) put(w *bitWriter, sym int) {
	if h.single {
		return
	}
	w.write(h.codes[sym], uint(h.lengths[sym]))
}

func newHuffCode(lengths []uint8) *huffCode {
	h := &huffCode{lengths: lengths, codes: make([]uint32, len(lengths))}
	var count [16]int
	used := 0
	for _, l := range lengths {
		if l > 0 {
			count[l]++
			used++
		}
	}
	h.single = used == 1
	var next [16]int
	code := 0
	for b := 1; b < 16; b++ {
		code = (code + count[b-1]) << 1
		next[b] = code
	}
	for s, l := range lengths {
		if l == 0 {
			continue
		}
		c := next[l]
		next[l]++
		h.codes[s] = uint32(bits.Reverse32(uint32(c)) >> (32 - uint(l)))
	}
	return h
}

// huffLengths builds Huffman code lengths limited to maxLen bits.
func huffLengths(freq []uint32, maxLen int) []uint8 {
	lengths := make([]uint8, len(freq))
	var syms []int
	for s, f := range freq {
		if f > 0 {
			syms = append(syms, s)
		}
	}
	switch len(syms) {
	case 0:
		return lengths
	case 1:
		lengths[syms[0]] = 1
		return lengths
	}
	f := make([]uint64, len(freq))
	for _, s := range syms {
		f[s] = uint64(freq[s])
	}
	for {
		if huffDepths(f, syms, lengths, maxLen) {
			return lengths
		}
		for _, s := range syms {
			f[s] = (f[s] + 1) / 2
		}
	}
}

// huffDepths runs the two-queue Huffman construction; false when a code
// would be longer than maxLen.
func huffDepths(f []uint64, syms []int, lengths []uint8, maxLen int) bool {
	type node struct {
		w           uint64
		sym         int
		left, right int
	}
	nodes := make([]node, 0, 2*len(syms))
	leaves := append([]int(nil), syms...)
	sort.SliceStable(leaves, func(a, b int) bool { return f[leaves[a]] < f[leaves[b]] })
	for _, s := range leaves {
		nodes = append(nodes, node{w: f[s], sym: s, left: -1, right: -1})
	}
	li, qi := 0, len(nodes)
	pick := func() int {
		if li < len(leaves) && (qi >= len(nodes) || nodes[li].w <= nodes[qi].w) {
			li++
			return li - 1
		}
		qi++
		return qi - 1
	}
	for (len(leaves)-li)+(len(nodes)-qi) > 1 {
		a := pick()
		b := pick()
		nodes = append(nodes, node{w: nodes[a].w + nodes[b].w, sym: -1, left: a, right: b})
	}
	ok := true
	var walk func(i, depth int)
	walk = func(i, depth int) {
		n := nodes[i]
		if n.sym >= 0 {
			if depth > maxLen {
				ok = false
			}
			lengths[n.sym] = uint8(min(depth, 255))
			return
		}
		walk(n.left, depth+1)
		walk(n.right, depth+1)
	}
	walk(len(nodes)-1, 0)
	return ok
}

var codeLengthOrder = [19]int{17, 18, 0, 1, 2, 3, 4, 5, 16, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

// writePrefixCode writes the prefix code for a histogram and returns it.
func writePrefixCode(w *bitWriter, freq []uint32) *huffCode {
	var used []int
	for s, f := range freq {
		if f > 0 {
			used = append(used, s)
		}
	}
	if len(used) == 0 {
		used = []int{0}
	}
	if len(used) <= 2 && used[len(used)-1] < 256 {
		// Simple code: one or two 8-bit symbols of length 1.
		w.write(1, 1)
		w.write(uint32(len(used)-1), 1)
		if used[0] < 2 {
			w.write(0, 1)
			w.write(uint32(used[0]), 1)
		} else {
			w.write(1, 1)
			w.write(uint32(used[0]), 8)
		}
		if len(used) == 2 {
			w.write(uint32(used[1]), 8)
		}
		lengths := make([]uint8, len(freq))
		for _, s := range used {
			lengths[s] = 1
		}
		return newHuffCode(lengths)
	}

	lengths := huffLengths(freq, 15)
	// Run-length tokens of the code lengths (16 = repeat previous
	// non-zero length 3-6 times, 17 = 3-10 zeros, 18 = 11-138 zeros).
	type tok struct {
		sym   int
		nbits uint
		extra uint32
	}
	var toks []tok
	for i := 0; i < len(lengths); {
		l := lengths[i]
		run := 1
		for i+run < len(lengths) && lengths[i+run] == l {
			run++
		}
		i += run
		if l == 0 {
			for run >= 3 {
				if run >= 11 {
					k := min(run, 138)
					toks = append(toks, tok{18, 7, uint32(k - 11)})
					run -= k
				} else {
					k := min(run, 10)
					toks = append(toks, tok{17, 3, uint32(k - 3)})
					run -= k
				}
			}
			for ; run > 0; run-- {
				toks = append(toks, tok{sym: 0})
			}
			continue
		}
		toks = append(toks, tok{sym: int(l)})
		run--
		for run >= 3 {
			k := min(run, 6)
			toks = append(toks, tok{16, 2, uint32(k - 3)})
			run -= k
		}
		for ; run > 0; run-- {
			toks = append(toks, tok{sym: int(l)})
		}
	}
	clFreq := make([]uint32, 19)
	for _, t := range toks {
		clFreq[t.sym]++
	}
	clLengths := huffLengths(clFreq, 7)
	cl := newHuffCode(clLengths)

	w.write(0, 1) // normal code
	n := 4
	for i := 18; i >= 0; i-- {
		if clLengths[codeLengthOrder[i]] != 0 {
			n = max(n, i+1)
			break
		}
	}
	w.write(uint32(n-4), 4)
	for i := 0; i < n; i++ {
		w.write(uint32(clLengths[codeLengthOrder[i]]), 3)
	}
	w.write(0, 1) // max_symbol = alphabet size
	for _, t := range toks {
		cl.put(w, t.sym)
		if t.nbits > 0 {
			w.write(t.extra, t.nbits)
		}
	}
	return newHuffCode(lengths)
}
