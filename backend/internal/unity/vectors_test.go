package unity

import (
	"compress/gzip"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
)

// The vectors come from tools/unitydump/make_image_vectors.py, which runs
// the same inputs through Pillow and UnityPy.

type vecImage struct {
	Mode string
	W, H int
	Pix  string
}

func (v vecImage) image(t *testing.T) *pimage {
	raw, err := hex.DecodeString(v.Pix)
	if err != nil {
		t.Fatal(err)
	}
	var mode pilMode
	bands := 0
	switch v.Mode {
	case "RGBA":
		mode, bands = modeRGBA, 4
	case "RGB":
		mode, bands = modeRGB, 3
	case "L":
		mode, bands = modeL, 1
	case "LA":
		mode, bands = modeLA, 2
	default:
		t.Fatalf("mode %s", v.Mode)
	}
	im := newPImage(mode, v.W, v.H)
	for i := 0; i < v.W*v.H; i++ {
		p := raw[i*bands : (i+1)*bands]
		o := im.pix[i*4 : i*4+4]
		switch mode {
		case modeRGBA:
			copy(o, p)
		case modeRGB:
			copy(o, p)
			o[3] = 255
		case modeL:
			o[0], o[1], o[2], o[3] = p[0], p[0], p[0], 255
		case modeLA:
			o[0], o[1], o[2], o[3] = p[0], p[0], p[0], p[1]
		}
	}
	return im
}

type vecWant struct {
	Error string
	Mode  string
	Size  []int
	Sha1  string
}

func imageResult(im *pimage) vecWant {
	n := im.NRGBA()
	h := sha1.Sum(n.Pix)
	return vecWant{Mode: modeNames[im.mode], Size: []int{im.w, im.h}, Sha1: hex.EncodeToString(h[:])}
}

func hexFloat(t *testing.T, s string) float64 {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 8 {
		t.Fatalf("bad float %q", s)
	}
	return math.Float64frombits(binary.LittleEndian.Uint64(b))
}

func floatHex(v float64) string {
	if math.IsNaN(v) {
		return "nan"
	}
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	return hex.EncodeToString(b[:])
}

func hexFloats(t *testing.T, l [][]string) [][]float64 {
	out := make([][]float64, len(l))
	for i, r := range l {
		for _, s := range r {
			out[i] = append(out[i], hexFloat(t, s))
		}
	}
	return out
}

func floatsHex(l [][]float64) [][]string {
	if l == nil {
		return nil
	}
	out := make([][]string, len(l))
	for i, r := range l {
		out[i] = []string{}
		for _, v := range r {
			out[i] = append(out[i], floatHex(v))
		}
	}
	return out
}

// guard runs fn, turning a fail() panic into an error.
func guard(fn func() vecWant) (w vecWant) {
	var err error
	func() {
		defer catch(&err)
		w = fn()
	}()
	if err != nil {
		return vecWant{Error: err.Error()}
	}
	return w
}

func sameResult(got, want vecWant) bool {
	if want.Error != "" || got.Error != "" {
		return (want.Error != "") == (got.Error != "")
	}
	return got.Mode == want.Mode && reflect.DeepEqual(got.Size, want.Size) && got.Sha1 == want.Sha1
}

// meshFromIndices makes a sprite mesh whose submeshes are the given
// triangle lists (topology Triangles).
func meshFromIndices(verts, uv [][]float64, subs [][][3]int) *spriteMesh {
	m := &spriteMesh{version: []int{2019, 4, 0, 0}, vertices: verts, uv0: uv, index: []int{}}
	for _, s := range subs {
		first := len(m.index) * 2
		for _, tri := range s {
			m.index = append(m.index, tri[0], tri[1], tri[2])
		}
		m.subMeshes = append(m.subMeshes, map[string]any{"firstByte": int64(first), "indexCount": int64(len(s) * 3), "topology": int64(0)})
	}
	return m
}

func TestImageVectors(t *testing.T) {
	f, err := os.Open("testdata/image_vectors.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []json.RawMessage
	}
	if err := json.NewDecoder(zr).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	fails := map[string]int{}
	for i, raw := range doc.Cases {
		var c struct {
			Kind string
			// polygon
			W, H int
			Pts  [][2]float64
			Ink  byte
			// images
			Src, Dst, Img, Tex, Alpha vecImage
			Size                      [2]int
			A                         []string
			Op                        string
			Box                       []string
			// triangles and meshes
			St, Dt      [3][2]int
			Verts, Uv   [][]string
			Tris        [][3]int
			Subs        json.RawMessage
			Ptu         string
			Version     []int
			Count       int64
			Channels    [][4]int64
			Data, Index string
			Format      int
			Want        json.RawMessage
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		counts[c.Kind]++
		ok := true
		var got any
		var want any
		switch c.Kind {
		case "polygon":
			var w string
			json.Unmarshal(c.Want, &w)
			m := newMask(c.W, c.H)
			pts := make([][2]float64, len(c.Pts))
			copy(pts, c.Pts)
			m.polygon(pts, c.Ink)
			l := make([]byte, len(m.pix))
			for j, v := range m.pix {
				if v != 0 {
					l[j] = 255
				}
			}
			h := sha1.Sum(l)
			got, want = hex.EncodeToString(h[:]), w
			ok = got == want
		case "linalg":
			var w any
			json.Unmarshal(c.Want, &w)
			var m [6][6]int64
			var y [6]int64
			for k := 0; k < 3; k++ {
				m[k] = [6]int64{int64(c.Dt[k][0]), int64(c.Dt[k][1]), 1, 0, 0, 0}
				m[k+3] = [6]int64{0, 0, 0, int64(c.Dt[k][0]), int64(c.Dt[k][1]), 1}
				y[k], y[k+3] = int64(c.St[k][0]), int64(c.St[k][1])
			}
			var res any
			var err error
			func() {
				defer catch(&err)
				a := linalgSolve(m, y)
				l := []any{}
				for _, v := range a {
					l = append(l, floatHex(v))
				}
				res = l
			}()
			if err != nil {
				res = "error"
			}
			if wm, isErr := w.(map[string]any); isErr {
				_ = wm
				w = "error"
			}
			got, want = res, w
			ok = reflect.DeepEqual(got, want)
		case "mesh":
			var w struct {
				Error     string
				Vertices  [][]string
				Uv0       [][]string
				Triangles json.RawMessage
			}
			json.Unmarshal(c.Want, &w)
			data, _ := hex.DecodeString(c.Data)
			index, _ := hex.DecodeString(c.Index)
			var subs [][3]int64
			json.Unmarshal(c.Subs, &subs)
			var chans []any
			for _, ch := range c.Channels {
				chans = append(chans, map[string]any{"stream": ch[0], "offset": ch[1], "format": ch[2], "dimension": ch[3]})
			}
			var sms []any
			for _, s := range subs {
				sms = append(sms, map[string]any{"firstByte": s[0], "indexCount": s[1], "topology": s[2]})
			}
			rd := map[string]any{
				"m_VertexData":  map[string]any{"m_VertexCount": c.Count, "m_Channels": chans, "m_DataSize": data},
				"m_IndexBuffer": index,
				"m_SubMeshes":   sms,
			}
			var mesh *spriteMesh
			var perr error
			func() { defer catch(&perr); mesh = processSpriteMesh(rd, c.Version) }()
			if (perr != nil) != (w.Error != "") {
				ok = false
				got, want = perr, w.Error
				break
			}
			if perr != nil {
				break
			}
			if !reflect.DeepEqual(floatsHex(mesh.vertices), w.Vertices) || !reflect.DeepEqual(floatsHex(mesh.uv0), w.Uv0) {
				ok = false
				got, want = []any{floatsHex(mesh.vertices), floatsHex(mesh.uv0)}, []any{w.Vertices, w.Uv0}
				break
			}
			var wt any
			json.Unmarshal(w.Triangles, &wt)
			var tris [][][]int
			var terr error
			func() { defer catch(&terr); tris = mesh.triangles() }()
			if _, isErr := wt.(map[string]any); isErr {
				ok = terr != nil
				got, want = tris, wt
				break
			}
			gb, _ := json.Marshal(tris)
			if tris != nil {
				for _, s := range tris {
					if s == nil {
						gb = nil
					}
				}
			}
			var gv any
			json.Unmarshal(gb, &gv)
			if gb == nil {
				// a nil submesh list marshals as null; Python has []
				norm := make([][][]int, len(tris))
				for j, s := range tris {
					norm[j] = s
					if s == nil {
						norm[j] = [][]int{}
					}
				}
				gb, _ = json.Marshal(norm)
				json.Unmarshal(gb, &gv)
			}
			got, want = gv, wt
			ok = terr == nil && reflect.DeepEqual(gv, wt)
		case "halves":
			var w string
			json.Unmarshal(c.Want, &w)
			var buf []byte
			for k := 0; k < 65536; k++ {
				v := halfToFloat(uint16(k))
				var b [8]byte
				if math.IsNaN(v) {
					buf = append(buf, b[:]...)
					buf = append(buf, 'n')
					continue
				}
				binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
				buf = append(buf, b[:]...)
			}
			h := sha1.Sum(buf)
			got, want = hex.EncodeToString(h[:]), w
			ok = got == want
		default:
			var w vecWant
			json.Unmarshal(c.Want, &w)
			var g vecWant
			switch c.Kind {
			case "affine":
				var a [6]float64
				for k := range a {
					a[k] = hexFloat(t, c.A[k])
				}
				src := c.Src.image(t)
				g = guard(func() vecWant { return imageResult(src.transformAffine(c.Size[0], c.Size[1], a)) })
			case "copytri":
				src, dst := c.Src.image(t), c.Dst.image(t)
				g = guard(func() vecWant { copyTriangle(src, c.St, dst, c.Dt); return imageResult(dst) })
			case "render":
				tex := c.Tex.image(t)
				m := meshFromIndices(hexFloats(t, c.Verts), hexFloats(t, c.Uv), [][][3]int{c.Tris})
				g = guard(func() vecWant { return imageResult(renderSpriteMesh(hexFloat(t, c.Ptu), m, tex)) })
			case "mask":
				var subs [][][3]int
				json.Unmarshal(c.Subs, &subs)
				img := c.Img.image(t)
				m := meshFromIndices(hexFloats(t, c.Verts), nil, subs)
				g = guard(func() vecWant { return imageResult(maskSprite(hexFloat(t, c.Ptu), m, img)) })
			case "transpose":
				img := c.Img.image(t)
				g = guard(func() vecWant {
					switch c.Op {
					case "FLIP_LEFT_RIGHT":
						return imageResult(img.flipLeftRight())
					case "FLIP_TOP_BOTTOM":
						return imageResult(img.flipTopBottom())
					case "ROTATE_180":
						return imageResult(img.rotate180())
					}
					return imageResult(img.rotate270())
				})
			case "crop":
				img := c.Img.image(t)
				b := make([]float64, 4)
				for k := range b {
					b[k] = hexFloat(t, c.Box[k])
				}
				g = guard(func() vecWant { return imageResult(img.crop(b[0], b[1], b[2], b[3])) })
			case "merge":
				img, alpha := c.Img.image(t), c.Alpha.image(t)
				g = guard(func() vecWant { return imageResult(mergeAlpha(img, alpha)) })
			case "raw":
				data, _ := hex.DecodeString(c.Data)
				g = guard(func() vecWant {
					im, err := parseImageData(data, c.W, c.H, c.Format, true)
					if err != nil {
						return vecWant{Error: err.Error()}
					}
					return imageResult(im)
				})
			default:
				t.Fatalf("case %d: unknown kind %s", i, c.Kind)
			}
			got, want = g, w
			ok = sameResult(g, w)
		}
		if !ok {
			fails[c.Kind]++
			if fails[c.Kind] <= 3 {
				t.Errorf("case %d (%s): got %v, want %v", i, c.Kind, trunc(got), trunc(want))
			}
		}
	}
	t.Logf("cases: %v", counts)
	if len(fails) > 0 {
		t.Errorf("failures: %v", fails)
	}
}

func trunc(v any) string {
	s := fmt.Sprint(v)
	if len(s) > 300 {
		s = s[:300] + "..."
	}
	return s
}
