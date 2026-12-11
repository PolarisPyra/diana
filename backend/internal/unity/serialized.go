package unity

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
)

// SerializedFile is an assets file (UnityPy files/SerializedFile.py).
type SerializedFile struct {
	env    *Env
	parent *bundleFile
	Name   string

	data          []byte
	bigEndian     bool
	platform      int32 // BuildTarget of the build
	formatVersion uint32
	dataOffset    int64
	UnityVersion  string
	version       []int // SerializedFile.version: up to four numbers
	typeTree      bool
	bigIDEnabled  bool
	types         []*serializedType
	refTypes      []*serializedType
	externals     []string
	objects       []*Object
	byPathID      map[int64]*Object
}

type serializedType struct {
	classID         int32
	scriptTypeIndex int16
	node            *Node
}

// Object is one entry of a serialized file's object table (ObjectReader).
type Object struct {
	File      *SerializedFile
	PathID    int64
	ClassID   int32
	byteStart int64
	byteSize  uint32
	typ       *serializedType
}

// Class IDs of the objects the readers use.
const (
	ClassTexture2D   = 28
	ClassSprite      = 213
	ClassSpriteAtlas = 687078895
)

var reNonDigit = regexp.MustCompile(`\D`)

func parseSerialized(env *Env, parent *bundleFile, name string, b []byte) *SerializedFile {
	sf := &SerializedFile{env: env, parent: parent, Name: filepath.Base(name), data: b, UnityVersion: "2.5.0f5",
		version: []int{0, 0, 0, 0}, typeTree: true, byPathID: map[int64]*Object{}}
	r := newReader(b, true)
	metadataSize := int64(r.u32())
	fileSize := int64(r.u32())
	sf.formatVersion = r.u32()
	sf.dataOffset = int64(r.u32())
	v := sf.formatVersion
	if v >= 9 {
		sf.bigEndian = r.boolean()
		r.take(3)
		if v >= 22 {
			r.u32()
			r.i64()
			sf.dataOffset = r.i64()
			r.i64()
		}
	} else {
		r.pos = int(fileSize - metadataSize)
		sf.bigEndian = r.boolean()
	}
	r.be = sf.bigEndian
	if v >= 7 {
		sf.setVersion(r.cstring())
	}
	if v >= 8 {
		sf.platform = r.i32()
	}
	if v >= 13 {
		sf.typeTree = r.boolean()
	}
	n := int(r.i32())
	for i := 0; i < n; i++ {
		sf.types = append(sf.types, sf.readType(r, false))
	}
	if v >= 7 && v < 14 {
		sf.bigIDEnabled = r.i32() != 0
	}
	n = int(r.i32())
	for i := 0; i < n; i++ {
		o := sf.readObject(r)
		if _, dup := sf.byPathID[o.PathID]; dup {
			// Python keeps the first insertion position and the last value.
			for j, old := range sf.objects {
				if old.PathID == o.PathID {
					sf.objects[j] = o
				}
			}
		} else {
			sf.objects = append(sf.objects, o)
		}
		sf.byPathID[o.PathID] = o
	}
	if v >= 11 {
		n = int(r.i32())
		for i := 0; i < n; i++ {
			r.i32()
			if v < 14 {
				r.i32()
			} else {
				r.align(4)
				r.i64()
			}
		}
	}
	n = int(r.i32())
	for i := 0; i < n; i++ {
		if v >= 6 {
			r.cstring()
		}
		if v >= 5 {
			r.take(16)
			r.i32()
		}
		sf.externals = append(sf.externals, r.cstring())
	}
	if v >= 20 {
		n = int(r.i32())
		for i := 0; i < n; i++ {
			sf.refTypes = append(sf.refTypes, sf.readType(r, true))
		}
	}
	if v >= 5 {
		r.cstring() // userInformation
	}
	return sf
}

func (sf *SerializedFile) setVersion(s string) {
	sf.UnityVersion = s
	if s == "" || s == "0.0.0" {
		if sf.parent != nil {
			s = sf.parent.versionEngine
		}
		if s == "" || s == "0.0.0" {
			fail("%s: no valid Unity version found", sf.Name)
		}
	}
	parts := reNonDigit.Split(s, -1)
	if len(parts) > 4 {
		parts = parts[:4]
	}
	sf.version = sf.version[:0]
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			fail("%s: bad Unity version %q", sf.Name, s)
		}
		sf.version = append(sf.version, n)
	}
}

func (sf *SerializedFile) readType(r *binReader, isRef bool) *serializedType {
	v := sf.formatVersion
	t := &serializedType{classID: r.i32(), scriptTypeIndex: -1}
	if v >= 16 {
		r.boolean()
	}
	if v >= 17 {
		t.scriptTypeIndex = r.i16()
	}
	if v >= 13 {
		if (isRef && t.scriptTypeIndex >= 0) || (v < 16 && t.classID < 0) || (v >= 16 && t.classID == 114) {
			r.take(16)
		}
		r.take(16)
	}
	if sf.typeTree {
		if v >= 12 || v == 10 {
			t.node = parseBlobTree(r, v)
		} else {
			t.node = parseLegacyTree(r, v)
		}
		if v >= 21 {
			if isRef {
				r.cstring()
				r.cstring()
				r.cstring()
			} else {
				k := int(r.i32())
				r.take(4 * k)
			}
		}
	}
	return t
}

func (sf *SerializedFile) readObject(r *binReader) *Object {
	v := sf.formatVersion
	o := &Object{File: sf}
	switch {
	case sf.bigIDEnabled:
		o.PathID = r.i64()
	case v < 14:
		o.PathID = int64(r.i32())
	default:
		r.align(4)
		o.PathID = r.i64()
	}
	if v >= 22 {
		o.byteStart = r.i64()
	} else {
		o.byteStart = int64(r.u32())
	}
	o.byteStart += sf.dataOffset
	o.byteSize = r.u32()
	typeID := r.i32()
	if v < 16 {
		o.ClassID = int32(r.u16())
		for _, t := range sf.types {
			if t.classID == typeID {
				o.typ = t
				break
			}
		}
	} else {
		if typeID < 0 || int(typeID) >= len(sf.types) {
			fail("%s: object type index %d out of range", sf.Name, typeID)
		}
		o.typ = sf.types[typeID]
		o.ClassID = o.typ.classID
	}
	if v < 11 {
		r.u16()
	}
	if v >= 11 && v < 17 {
		sti := r.i16()
		if o.typ != nil {
			o.typ.scriptTypeIndex = sti
		}
	}
	if v == 15 || v == 16 {
		r.u8()
	}
	return o
}

// Objects returns the file's objects in table order.
func (sf *SerializedFile) Objects() []*Object { return sf.objects }

// Object returns the object with the given path id, or nil.
func (sf *SerializedFile) Object(pathID int64) *Object { return sf.byPathID[pathID] }

// Version is the file's Unity version as UnityPy's version tuple.
func (sf *SerializedFile) Version() []int { return sf.version }

func (o *Object) node() (*Node, error) {
	if o.typ != nil && o.typ.node != nil {
		return o.typ.node, nil
	}
	return tpkNode(o.ClassID, o.File.version)
}

// Read decodes the object with its type tree into nested maps: classes are
// map[string]any keyed by field name, arrays are []any (UInt8 arrays are
// []byte), pairs are [2]any, integers are int64 (uint64 for 64-bit unsigned),
// floats are float64. Like UnityPy's check_read, reading fewer or more
// bytes than the object's size is an error.
func (o *Object) Read() (val map[string]any, err error) {
	defer catch(&err)
	node, err := o.node()
	if err != nil {
		return nil, err
	}
	sf := o.File
	end := o.byteStart + int64(o.byteSize)
	if o.byteStart < 0 || end > int64(len(sf.data)) {
		return nil, fmt.Errorf("object %d of %s lies outside the file", o.PathID, sf.Name)
	}
	r := newReader(sf.data[o.byteStart:end], sf.bigEndian)
	v := readValue(node, r, &readConfig{})
	if r.pos != int(o.byteSize) {
		return nil, fmt.Errorf("expected to read %d bytes, but read %d bytes", o.byteSize, r.pos)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("object %d of %s is not a class", o.PathID, sf.Name)
	}
	return m, nil
}
