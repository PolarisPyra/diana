package unity

import (
	"encoding/binary"
	"math"
	"strconv"
)

// spriteMesh is what UnityPy's MeshHandler gives for a SpriteRenderData:
// vertex positions, UV0, the index buffer and the submeshes.
type spriteMesh struct {
	version   []int
	vertices  [][]float64 // nil when the mesh has none
	uv0       [][]float64
	index     []int // nil when the render data has no index buffer
	subMeshes []any
}

// versionAtLeast compares like Python tuples: version >= want.
func versionAtLeast(version []int, want ...int) bool {
	for i := 0; i < len(version) && i < len(want); i++ {
		if version[i] != want[i] {
			return version[i] > want[i]
		}
	}
	return len(version) >= len(want)
}

type channelInfo struct{ stream, offset, format, dimension int }

type streamInfo struct{ channelMask, offset, stride int }

// processSpriteMesh is MeshHandler(rd, version).process() for sprite render
// data. Errors are raised with fail.
func processSpriteMesh(rd map[string]any, version []int) *spriteMesh {
	m := &spriteMesh{version: version}
	vd := fMap(rd, "m_VertexData")
	var channels []channelInfo
	var streams []streamInfo
	switch {
	case version[0] < 4:
		fail("sprites from Unity %d are not supported", version[0])
	case version[0] == 4:
		for _, c := range fList(vd, "m_Channels") {
			channels = append(channels, readChannel(c))
		}
		for _, s := range fList(vd, "m_Streams") {
			sm, ok := s.(map[string]any)
			if !ok {
				fail("bad stream info")
			}
			streams = append(streams, streamInfo{int(fInt(sm, "channelMask")), int(fInt(sm, "offset")), int(fInt(sm, "stride"))})
		}
	default:
		for _, c := range fList(vd, "m_Channels") {
			channels = append(channels, readChannel(c))
		}
		streams = m.getStreams(channels, int(fInt(vd, "m_VertexCount")))
	}

	// copy_from_spriterenderdata
	if ib, ok := rd["m_IndexBuffer"]; ok && len(fBytes(map[string]any{"b": ib}, "b")) > 0 {
		m.unpackIndices(fBytes(rd, "m_IndexBuffer"))
	} else if ind, ok := rd["indices"]; ok {
		l := fList(map[string]any{"l": ind}, "l")
		if len(l) > 0 {
			b := make([]byte, len(l))
			for i, x := range l {
				n, ok := x.(int64)
				if !ok || n < 0 || n > 255 {
					fail("bytes must be in range(0, 256)")
				}
				b[i] = byte(n)
			}
			m.unpackIndices(b)
		}
	}
	if vs, ok := rd["vertices"]; ok {
		l := fList(map[string]any{"l": vs}, "l")
		if len(l) > 0 {
			for _, v := range l {
				vm, _ := v.(map[string]any)
				if vm == nil {
					fail("bad sprite vertex")
				}
				p := fMap(vm, "pos")
				m.vertices = append(m.vertices, []float64{fFloat(p, "x"), fFloat(p, "y"), fFloat(p, "z")})
			}
			if first, _ := l[0].(map[string]any); first["uv"] != nil {
				for _, v := range l {
					uv := fMap(v.(map[string]any), "uv")
					m.uv0 = append(m.uv0, []float64{fFloat(uv, "x"), fFloat(uv, "y")})
				}
			}
		}
	}
	if versionAtLeast(version, 3, 5) {
		m.readVertexData(vd, channels, streams)
	}
	m.subMeshes = fList(rd, "m_SubMeshes")
	return m
}

func readChannel(c any) channelInfo {
	cm, ok := c.(map[string]any)
	if !ok {
		fail("bad channel info")
	}
	return channelInfo{int(fInt(cm, "stream")), int(fInt(cm, "offset")), int(fInt(cm, "format")), int(fInt(cm, "dimension"))}
}

// unpackIndices reads the index buffer as little-endian uint16s (sprite
// render data always uses 16-bit indices).
func (m *spriteMesh) unpackIndices(b []byte) {
	if len(b)%2 != 0 {
		fail("unpack requires a buffer of %d bytes", len(b)/2*2)
	}
	m.index = make([]int, len(b)/2)
	for i := range m.index {
		m.index[i] = int(binary.LittleEndian.Uint16(b[i*2:]))
	}
}

// channelType is get_channel_dtype: the struct letter of a component.
func (m *spriteMesh) channelType(c channelInfo) byte {
	var table string
	switch {
	case m.version[0] < 2017:
		table = "feBBI"
	case m.version[0] < 2019:
		table = "feBBbHhBbHhIi"
	default:
		table = "feBbHhBbHhIi"
	}
	if c.format < 0 || c.format >= len(table) {
		fail("%d is not a valid vertex format", c.format)
	}
	return table[c.format]
}

func componentSize(t byte) int {
	switch t {
	case 'B', 'b':
		return 1
	case 'e', 'H', 'h':
		return 2
	}
	return 4
}

// getStreams is MeshHandler.get_streams.
func (m *spriteMesh) getStreams(channels []channelInfo, vertexCount int) []streamInfo {
	if len(channels) == 0 {
		fail("max() arg is an empty sequence")
	}
	streamCount := 0
	for _, c := range channels {
		streamCount = max(streamCount, c.stream)
	}
	streamCount++
	var streams []streamInfo
	offset := 0
	for s := 0; s < streamCount; s++ {
		mask, stride := 0, 0
		for chn, c := range channels {
			if c.stream == s && c.dimension > 0 {
				mask |= 1 << chn
				stride += (c.dimension & 0xF) * componentSize(m.channelType(c))
			}
		}
		streams = append(streams, streamInfo{mask, offset, stride})
		offset += vertexCount * stride
		offset = (offset + 15) &^ 15
	}
	return streams
}

// readVertexData is MeshHandler.read_vertex_data, keeping the vertex and
// UV0 channels.
func (m *spriteMesh) readVertexData(vd map[string]any, channels []channelInfo, streams []streamInfo) {
	vertexCount := int(fInt(vd, "m_VertexCount"))
	data := fBytes(vd, "m_DataSize")
	for chn, c := range channels {
		if c.dimension == 0 {
			continue
		}
		if c.stream < 0 || c.stream >= len(streams) {
			fail("list index out of range")
		}
		st := streams[c.stream]
		// channelMask = bin(mask)[::-1]; channelMask[chn] == "1"
		bits := []byte(strconv.FormatInt(int64(st.channelMask), 2))
		if st.channelMask < 0 {
			fail("negative channel mask")
		}
		rev := append([]byte(nil), bits...)
		for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
			rev[i], rev[j] = rev[j], rev[i]
		}
		rev = append(rev, 'b', '0')
		if chn >= len(rev) {
			fail("string index out of range")
		}
		if rev[chn] != '1' {
			continue
		}
		if m.version[0] < 2018 && chn == 2 && c.format == 2 {
			c.dimension = 4
		}
		t := m.channelType(c)
		size := componentSize(t)
		dim := c.dimension & 0xF
		// UnityPyBoost.unpack_vertexdata's bounds check, made even when there
		// are no vertices; it compares unsigned, so a negative end fails too
		if end := st.offset + c.offset + st.stride*(vertexCount-1) + size*dim; end < 0 || end > len(data) {
			fail("Vertex data access out of bounds")
		}
		comps := make([][]float64, vertexCount)
		for v := 0; v < vertexCount; v++ {
			comps[v] = make([]float64, dim)
			for d := 0; d < dim; d++ {
				off := st.offset + c.offset + st.stride*v + size*d
				if off < 0 || off+size > len(data) {
					fail("vertex data is too short")
				}
				comps[v][d] = readComponent(data[off:off+size], t)
			}
		}
		if m.version[0] >= 2018 {
			switch chn {
			case 0:
				m.vertices = comps
			case 4:
				m.uv0 = comps
			}
			if chn > 13 {
				fail("Unknown channel %d", chn)
			}
		} else {
			switch chn {
			case 0:
				m.vertices = comps
			case 3:
				m.uv0 = comps
			}
			if chn > 7 {
				fail("Unknown channel %d", chn)
			}
		}
	}
}

func readComponent(b []byte, t byte) float64 {
	switch t {
	case 'f':
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	case 'e':
		return halfToFloat(binary.LittleEndian.Uint16(b))
	case 'B':
		return float64(b[0])
	case 'b':
		return float64(int8(b[0]))
	case 'H':
		return float64(binary.LittleEndian.Uint16(b))
	case 'h':
		return float64(int16(binary.LittleEndian.Uint16(b)))
	case 'I':
		return float64(binary.LittleEndian.Uint32(b))
	case 'i':
		return float64(int32(binary.LittleEndian.Uint32(b)))
	}
	fail("bad component type %c", t)
	return 0
}

// halfToFloat converts an IEEE half to float64 exactly (struct "e").
func halfToFloat(h uint16) float64 {
	sign := 1.0
	if h&0x8000 != 0 {
		sign = -1
	}
	exp := int(h>>10) & 0x1F
	frac := float64(h & 0x3FF)
	switch exp {
	case 0:
		return sign * math.Ldexp(frac, -24)
	case 31:
		if frac == 0 {
			return math.Inf(int(sign))
		}
		return math.NaN()
	}
	return sign * math.Ldexp(1024+frac, exp-25)
}

// triangles is MeshHandler.get_triangles: one list of index triples per
// submesh. A short final group is kept short, as Python's slicing does;
// the callers fail on it like Python's tuple unpacking.
func (m *spriteMesh) triangles() [][][]int {
	if m.index == nil {
		fail("sprite mesh has no index buffer")
	}
	slice := func(a, b int) []int {
		a = min(max(a, 0), len(m.index))
		b = min(max(b, a), len(m.index))
		return m.index[a:b]
	}
	out := [][][]int{}
	for _, s := range m.subMeshes {
		sm, ok := s.(map[string]any)
		if !ok {
			fail("bad submesh")
		}
		first := pyFloorDiv(int(fInt(sm, "firstByte")), 2)
		count := int(fInt(sm, "indexCount"))
		topology := int(fInt(sm, "topology"))
		var tris [][]int
		switch {
		case topology == 0:
			idx := slice(first, first+count)
			for i := 0; i < len(idx); i += 3 {
				tris = append(tris, idx[i:min(i+3, len(idx))])
			}
		case m.version[0] < 4 || topology == 1:
			for i := 0; i < count-2; i++ {
				t := slice(first+i, first+i+3)
				if len(t) != 3 {
					fail("not enough values to unpack (expected 3, got %d)", len(t))
				}
				a, b, c := t[0], t[1], t[2]
				if a == b || a == c || b == c {
					continue
				}
				if i&1 != 0 {
					tris = append(tris, []int{b, a, c})
				} else {
					tris = append(tris, []int{a, b, c})
				}
			}
		case topology == 2:
			for i := first; i < first+count; i += 4 {
				q := slice(i, i+4)
				if len(q) != 4 {
					fail("not enough values to unpack (expected 4, got %d)", len(q))
				}
				// Python fills a list of indexCount // 2 slots, so a count
				// that is not a multiple of four overflows it
				if len(tris)+2 > count/2 {
					fail("list assignment index out of range")
				}
				tris = append(tris, []int{q[0], q[1], q[2]}, []int{q[0], q[2], q[3]})
			}
		default:
			fail("Failed getting triangles. Submesh topology is lines or points.")
		}
		out = append(out, tris)
	}
	return out
}

func pyFloorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}
