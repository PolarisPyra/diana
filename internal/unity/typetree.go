package unity

// Type tree nodes and the generic value reader (UnityPy helpers/TypeTreeNode.py
// and TypeTreeHelper.py).

// Node is one type tree node.
type Node struct {
	Level    int
	Type     string
	Name     string
	ByteSize int32
	Version  int32
	MetaFlag int32
	Children []*Node
}

const alignBytes = 0x4000

func (n *Node) aligned() bool { return n.MetaFlag&alignBytes != 0 }

// buildTree is TypeTreeNode.from_list / the tail of parse_blob.
func buildTree(nodes []*Node) *Node {
	if len(nodes) == 0 {
		fail("empty type tree")
	}
	fake := &Node{Level: -1}
	stack := []*Node{fake}
	parent, prev := fake, fake
	for _, n := range nodes {
		if n.Level > prev.Level {
			stack = append(stack, parent)
			parent = prev
		} else if n.Level < prev.Level {
			for n.Level <= parent.Level {
				if len(stack) == 0 {
					fail("bad type tree levels")
				}
				parent = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
		}
		parent.Children = append(parent.Children, n)
		prev = n
	}
	return fake.Children[0]
}

func parseBlobTree(r *binReader, version uint32) *Node {
	count := int(r.i32())
	strSize := int(r.i32())
	if count < 0 || strSize < 0 {
		fail("bad type tree sizes")
	}
	nodeSize := 24
	if version >= 19 {
		nodeSize = 32
	}
	raw := newReader(r.take(nodeSize*count), r.be)
	strs := r.take(strSize)
	str := func(v uint32) string {
		if v&0x80000000 == 0 {
			sr := newReader(strs, r.be)
			sr.pos = int(v)
			return sr.cstring()
		}
		return commonString(v & 0x7FFFFFFF)
	}
	nodes := make([]*Node, 0, count)
	for i := 0; i < count; i++ {
		n := &Node{}
		n.Version = int32(raw.i16())
		n.Level = int(raw.u8())
		raw.u8() // type flags
		typeOff := raw.u32()
		nameOff := raw.u32()
		n.ByteSize = raw.i32()
		raw.i32() // index
		n.MetaFlag = raw.i32()
		if version >= 19 {
			raw.u64() // ref type hash
		}
		n.Type = str(typeOff)
		n.Name = str(nameOff)
		nodes = append(nodes, n)
	}
	return buildTree(nodes)
}

func parseLegacyTree(r *binReader, version uint32) *Node {
	var nodes []*Node
	var walk func(level int)
	walk = func(level int) {
		n := &Node{Level: level}
		n.Type = r.cstring()
		n.Name = r.cstring()
		n.ByteSize = r.i32()
		if version == 2 {
			r.i32()
		}
		if version != 3 {
			r.i32()
		}
		r.i32() // type flags
		n.Version = r.i32()
		if version != 3 {
			n.MetaFlag = r.i32()
		}
		nodes = append(nodes, n)
		children := int(r.i32())
		for i := 0; i < children; i++ {
			walk(level + 1)
		}
	}
	walk(0)
	return buildTree(nodes)
}

type readConfig struct{ hasRegistry bool }

func readPrimitive(t string, r *binReader) (any, bool) {
	switch t {
	case "SInt8":
		return int64(r.i8()), true
	case "UInt8", "char":
		return int64(r.u8()), true
	case "short", "SInt16":
		return int64(r.i16()), true
	case "unsigned short", "UInt16":
		return int64(r.u16()), true
	case "int", "SInt32":
		return int64(r.i32()), true
	case "unsigned int", "UInt32", "Type*":
		return int64(r.u32()), true
	case "long long", "SInt64":
		return r.i64(), true
	case "unsigned long long", "UInt64", "FileSize":
		return r.u64(), true
	case "float":
		return float64(r.f32()), true
	case "double":
		return r.f64(), true
	case "bool":
		return r.boolean(), true
	case "string":
		return r.alignedString(), true
	case "TypelessData":
		return r.bytes(int(r.i32())), true
	}
	return nil, false
}

func readValue(n *Node, r *binReader, cfg *readConfig) any {
	align := n.aligned()
	var value any
	if v, ok := readPrimitive(n.Type, r); ok {
		value = v
	} else if n.Type == "pair" {
		if len(n.Children) < 2 {
			fail("pair node without two children")
		}
		value = [2]any{readValue(n.Children[0], r, cfg), readValue(n.Children[1], r, cfg)}
	} else if n.Type == "ReferencedObject" {
		fail("managed references are not supported")
	} else if len(n.Children) > 0 && n.Children[0].Type == "Array" {
		arr := n.Children[0]
		if arr.aligned() {
			align = true
		}
		size := int(r.i32())
		if size < 0 {
			fail("Negative length read from TypeTree")
		}
		if len(arr.Children) < 2 {
			fail("Array node without element type")
		}
		sub := arr.Children[1]
		if sub.aligned() {
			value = readValueArray(sub, r, cfg, size)
		} else {
			value = readList(sub, r, cfg, size)
		}
	} else {
		m := make(map[string]any, len(n.Children))
		for _, c := range n.Children {
			cc := cfg
			if c.Type == "ManagedReferencesRegistry" {
				if cfg.hasRegistry {
					continue
				}
				cc = &readConfig{hasRegistry: true}
				cfg = cc
			}
			m[c.Name] = readValue(c, r, cc)
		}
		value = m
	}
	if align {
		r.align(4)
	}
	return value
}

// readList reads size values of an unaligned element type.
func readList(sub *Node, r *binReader, cfg *readConfig, size int) any {
	if (sub.Type == "UInt8" || sub.Type == "char") && !sub.aligned() {
		return r.bytes(size)
	}
	if size > len(r.b)-r.pos {
		fail("array of %d elements past the end", size)
	}
	out := make([]any, size)
	for i := range out {
		out[i] = readValue(sub, r, cfg)
	}
	return out
}

func readValueArray(n *Node, r *binReader, cfg *readConfig, size int) any {
	align := n.aligned()
	if size > len(r.b)-r.pos {
		fail("array of %d elements past the end", size)
	}
	var value any
	switch {
	case n.Type == "UInt8" || n.Type == "char":
		value = r.bytes(size)
	case isPrimitive(n.Type):
		out := make([]any, size)
		for i := range out {
			out[i], _ = readPrimitive(n.Type, r)
		}
		value = out
	case n.Type == "pair":
		if len(n.Children) < 2 {
			fail("pair node without two children")
		}
		k, v := n.Children[0], n.Children[1]
		read := func(x *Node) any {
			if p, ok := readPrimitive(x.Type, r); ok {
				return p
			}
			return readValue(x, r, cfg)
		}
		out := make([]any, size)
		for i := range out {
			a := read(k)
			out[i] = [2]any{a, read(v)}
		}
		value = out
	case n.Type == "ReferencedObject":
		fail("managed references are not supported")
	case len(n.Children) > 0 && n.Children[0].Type == "Array":
		arr := n.Children[0]
		if arr.aligned() {
			align = true
		}
		if len(arr.Children) < 2 {
			fail("Array node without element type")
		}
		sub := arr.Children[1]
		out := make([]any, size)
		for i := range out {
			cnt := int(r.i32())
			if cnt < 0 {
				fail("Negative length read from TypeTree")
			}
			if sub.aligned() {
				out[i] = readValueArray(sub, r, cfg, cnt)
			} else {
				out[i] = readList(sub, r, cfg, cnt)
			}
		}
		value = out
	default:
		out := make([]any, size)
		for i := range out {
			m := make(map[string]any, len(n.Children))
			for _, c := range n.Children {
				m[c.Name] = readValue(c, r, cfg)
			}
			out[i] = m
		}
		value = out
	}
	if align {
		r.align(4)
	}
	return value
}

func isPrimitive(t string) bool {
	switch t {
	case "SInt8", "UInt8", "char", "short", "SInt16", "unsigned short", "UInt16", "int", "SInt32",
		"unsigned int", "UInt32", "Type*", "long long", "SInt64", "unsigned long long", "UInt64",
		"FileSize", "float", "double", "bool", "string", "TypelessData":
		return true
	}
	return false
}
