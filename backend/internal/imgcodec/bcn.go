// Package imgcodec holds the image codecs shared by the static data readers:
// a lossless WebP encoder and BCn block decoders that match Pillow.
package imgcodec

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
)

type rgba8 [4]uint8

func decode565(c uint16) rgba8 {
	r := uint8((c & 0xf800) >> 8)
	r |= r >> 5
	g := uint8((c & 0x7e0) >> 3)
	g |= g >> 6
	b := uint8((c & 0x1f) << 3)
	b |= b >> 5
	return rgba8{r, g, b, 255}
}

// bc1Colors decodes a BC1 colour block (Pillow's decode_bc1_color).
func bc1Colors(src []byte, separateAlpha bool, out *[16]rgba8) {
	c0 := binary.LittleEndian.Uint16(src)
	c1 := binary.LittleEndian.Uint16(src[2:])
	lut := [4]rgba8{decode565(c0), decode565(c1)}
	p0, p1 := lut[0], lut[1]
	if c0 > c1 || separateAlpha {
		for i := 0; i < 3; i++ {
			lut[2][i] = uint8((2*int(p0[i]) + int(p1[i])) / 3)
			lut[3][i] = uint8((int(p0[i]) + 2*int(p1[i])) / 3)
		}
		lut[2][3], lut[3][3] = 255, 255
	} else {
		for i := 0; i < 3; i++ {
			lut[2][i] = uint8((int(p0[i]) + int(p1[i])) / 2)
		}
		lut[2][3] = 255
		lut[3] = rgba8{}
	}
	idx := binary.LittleEndian.Uint32(src[4:])
	for i := 0; i < 16; i++ {
		out[i] = lut[(idx>>(2*i))&3]
	}
}

// bc3Alpha decodes an 8-byte BC3/BC4 alpha block into one channel.
func bc3Alpha(src []byte, ch int, out *[16]rgba8) {
	a0, a1 := int(src[0]), int(src[1])
	var lut [8]uint8
	lut[0], lut[1] = uint8(a0), uint8(a1)
	if a0 > a1 {
		for i := 2; i < 8; i++ {
			lut[i] = uint8(((8-i)*a0 + (i-1)*a1) / 7)
		}
	} else {
		for i := 2; i < 6; i++ {
			lut[i] = uint8(((6-i)*a0 + (i-1)*a1) / 5)
		}
		lut[6], lut[7] = 0, 255
	}
	var bitsBuf uint64
	for i := 0; i < 6; i++ {
		bitsBuf |= uint64(src[2+i]) << (8 * i)
	}
	for i := 0; i < 16; i++ {
		out[i][ch] = lut[(bitsBuf>>(3*i))&7]
	}
}

// DecodeBC decodes BC1-BC5 and BC7 (bc = 1..5, 7) block data into img, the way
// Pillow's BcnDecode.c does: BC4 is grey, BC5 is (R, G, 0). The data must
// cover every 4x4 block; pixels outside img are dropped.
func DecodeBC(img *image.NRGBA, data []byte, bc int) error {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	bw, bh := (w+3)/4, (h+3)/4
	blockSize := 16
	switch bc {
	case 1, 4:
		blockSize = 8
	case 2, 3, 5, 7:
	default:
		return fmt.Errorf("unsupported BC%d", bc)
	}
	if len(data) < bw*bh*blockSize {
		return errors.New("image file is truncated")
	}
	var px [16]rgba8
	for by := 0; by < bh; by++ {
		for bx := 0; bx < bw; bx++ {
			src := data[(by*bw+bx)*blockSize:]
			switch bc {
			case 1:
				bc1Colors(src, false, &px)
			case 2:
				bc1Colors(src[8:], true, &px)
				a := binary.LittleEndian.Uint64(src)
				for i := 0; i < 16; i++ {
					v := uint8((a >> (4 * i)) & 0xf)
					px[i][3] = v | v<<4
				}
			case 3:
				bc1Colors(src[8:], true, &px)
				bc3Alpha(src, 3, &px)
			case 4:
				bc3Alpha(src, 0, &px)
				for i := range px {
					px[i] = rgba8{px[i][0], px[i][0], px[i][0], 255}
				}
			case 7:
				bc7Block(src, &px)
			case 5:
				bc3Alpha(src, 0, &px)
				bc3Alpha(src[8:], 1, &px)
				for i := range px {
					px[i][2], px[i][3] = 0, 255
				}
			}
			for i := 0; i < 16; i++ {
				x, y := bx*4+i%4, by*4+i/4
				if x >= w || y >= h {
					continue
				}
				copy(img.Pix[y*img.Stride+x*4:], px[i][:])
			}
		}
	}
	return nil
}
