// Package eaapi is the e-amusement wire format: binary XML (kbinxml) and its
// text form, the RC4 transport crypt, lz77, card number conversion and model
// strings. It is a port of ARTEMiS's core/eaapi.
package eaapi

// Type is a node value type. Kind is the struct format letter of one element
// (b B h H i I q Q f d), 's' for strings, 'S' for blobs and 0 for void.
type Type struct {
	ID    byte
	Kind  byte
	Count int
	Names []string
	Bool  bool
}

// Name is the name used in text XML (__type).
func (t *Type) Name() string { return t.Names[0] }

func (t *Type) elemSize() int {
	switch t.Kind {
	case 'b', 'B':
		return 1
	case 'h', 'H':
		return 2
	case 'i', 'I', 'f':
		return 4
	case 'q', 'Q', 'd':
		return 8
	}
	return 0
}

// Size is the byte size of one value (0 for void, strings and blobs).
func (t *Type) Size() int { return t.elemSize() * t.Count }

func (t *Type) isInt() bool {
	switch t.Kind {
	case 'b', 'B', 'h', 'H', 'i', 'I', 'q', 'Q':
		return true
	}
	return false
}

func (t *Type) isFloat() bool { return t.Kind == 'f' || t.Kind == 'd' }

func ty(id byte, kind byte, count int, names ...string) *Type {
	return &Type{ID: id, Kind: kind, Count: count, Names: names}
}

func tb(id byte, count int, names ...string) *Type {
	t := ty(id, 'b', count, names...)
	t.Bool = true
	return t
}

// The node types. Order matters: lookups by id or name take the first match,
// as eaapi's Type enum does.
var (
	Void   = ty(0x01, 0, 0, "void")
	S8     = ty(0x02, 'b', 1, "s8")
	U8     = ty(0x03, 'B', 1, "u8")
	S16    = ty(0x04, 'h', 1, "s16")
	U16    = ty(0x05, 'H', 1, "u16")
	S32    = ty(0x06, 'i', 1, "s32")
	U32    = ty(0x07, 'I', 1, "u32")
	S64    = ty(0x08, 'q', 1, "s64")
	U64    = ty(0x09, 'Q', 1, "u64")
	Blob   = ty(0x0a, 'S', 1, "bin", "binary")
	Str    = ty(0x0b, 's', 1, "str", "string")
	IPv4   = ty(0x0c, 'B', 4, "ip4")
	Time   = ty(0x0d, 'I', 1, "time")
	Float  = ty(0x0e, 'f', 1, "float", "f")
	Double = ty(0x0f, 'd', 1, "double", "d")

	TwoS8     = ty(0x10, 'b', 2, "2s8")
	TwoU8     = ty(0x11, 'B', 2, "2u8")
	TwoS16    = ty(0x12, 'h', 2, "2s16")
	TwoU16    = ty(0x13, 'H', 2, "2u16")
	TwoS32    = ty(0x14, 'i', 2, "2s32")
	TwoU32    = ty(0x15, 'I', 2, "2u32")
	TwoS64    = ty(0x16, 'q', 2, "2s64", "vs64")
	TwoU64    = ty(0x17, 'Q', 2, "2u64", "vu64")
	TwoFloat  = ty(0x18, 'f', 2, "2f")
	TwoDouble = ty(0x19, 'd', 2, "2d", "vd")

	ThreeS8     = ty(0x1a, 'b', 3, "3s8")
	ThreeU8     = ty(0x1b, 'B', 3, "3u8")
	ThreeS16    = ty(0x1c, 'h', 3, "3s16")
	ThreeU16    = ty(0x1d, 'H', 3, "3u16")
	ThreeS32    = ty(0x1e, 'i', 3, "3s32")
	ThreeU32    = ty(0x1f, 'I', 3, "3u32")
	ThreeS64    = ty(0x20, 'q', 3, "3s64")
	ThreeU64    = ty(0x21, 'Q', 3, "3u64")
	ThreeFloat  = ty(0x22, 'f', 3, "3f")
	ThreeDouble = ty(0x23, 'd', 3, "3d")

	FourS8     = ty(0x24, 'b', 4, "4s8")
	FourU8     = ty(0x25, 'B', 4, "4u8")
	FourS16    = ty(0x26, 'h', 4, "4s16")
	FourU16    = ty(0x27, 'H', 4, "4u16")
	FourS32    = ty(0x28, 'i', 4, "4s32", "vs32")
	FourU32    = ty(0x29, 'I', 4, "4u32", "vs32")
	FourS64    = ty(0x2a, 'q', 4, "4s64")
	FourU64    = ty(0x2b, 'Q', 4, "4u64")
	FourFloat  = ty(0x2c, 'f', 4, "4f", "vf")
	FourDouble = ty(0x2d, 'd', 4, "4d")

	VecS8  = ty(0x30, 'b', 16, "vs8")
	VecU8  = ty(0x31, 'B', 16, "vu8")
	VecS16 = ty(0x32, 'h', 8, "vs16")
	VecU16 = ty(0x33, 'H', 8, "vu16")

	Bool      = tb(0x34, 1, "bool", "b")
	TwoBool   = tb(0x35, 2, "2b")
	ThreeBool = tb(0x36, 3, "3b")
	FourBool  = tb(0x37, 4, "4b")
	VecBool   = tb(0x38, 16, "vb")
)

var allTypes = []*Type{
	Void, S8, U8, S16, U16, S32, U32, S64, U64, Blob, Str, IPv4, Time, Float, Double,
	TwoS8, TwoU8, TwoS16, TwoU16, TwoS32, TwoU32, TwoS64, TwoU64, TwoFloat, TwoDouble,
	ThreeS8, ThreeU8, ThreeS16, ThreeU16, ThreeS32, ThreeU32, ThreeS64, ThreeU64, ThreeFloat, ThreeDouble,
	FourS8, FourU8, FourS16, FourU16, FourS32, FourU32, FourS64, FourU64, FourFloat, FourDouble,
	VecS8, VecU8, VecS16, VecU16, Bool, TwoBool, ThreeBool, FourBool, VecBool,
}

const (
	attrByte  = 0x2E
	endNode   = 0xFE
	endDoc    = 0xFF
	arrayBit  = 0x40
	arrayMask = arrayBit - 1

	nameMaxCompressed   = 0x24
	nameMaxDecompressed = 0x1000

	packAlphabet = "0123456789:ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"

	contentCompFull    = 0x42
	contentCompSchema  = 0x43
	contentFingerprint = 0x44
	contentASCIIFull   = 0x45
	contentASCIISchema = 0x46
)

// TypeByID returns the type for a schema type byte (array bit ignored).
func TypeByID(id byte) *Type {
	id &= arrayMask
	for _, t := range allTypes {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// TypeByName returns the type for a text XML __type name.
func TypeByName(name string) *Type {
	for _, t := range allTypes {
		for _, n := range t.Names {
			if n == name {
				return t
			}
		}
	}
	return nil
}

// Fault codes sent in a response's fault attribute.
const (
	FaultBadPCBID             = "0100"
	FaultBadArcade            = "0101"
	FaultBadGame              = "0102"
	FaultOutOfService         = "0117"
	FaultEAEnded              = "0121"
	FaultMalformedRequest     = "0125"
	FaultEARegistrationNeeded = "0127"
	FaultMaintenance          = "0128"
	FaultGameOld              = "0133"
	FaultGameUnsupported      = "0138"
)
