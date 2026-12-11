package chuniread

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// This file replaces the xsdata dataclasses of read.py. xsdata (with
// fail_on_unknown_properties=False) matches unqualified child elements by
// local name, takes the first of duplicated elements, ignores unknown ones
// and raises TypeError when a field without a default is missing. The
// accessors below reproduce that; see parseError for how failures map to the
// Python exceptions.

const xsiNS = "http://www.w3.org/2001/XMLSchema-instance"

type parseKind int

const (
	// kindParser is xsdata's ParserError (no document element at all).
	kindParser parseKind = iota
	// kindType is the TypeError a dataclass raises when a required field is
	// missing. Values that do not convert (xsdata only warned and kept the
	// raw string) are reported as this kind too.
	kindType
	// kindContext is XmlContextError (an element where a primitive value
	// was expected has child elements).
	kindContext
)

type parseError struct {
	kind parseKind
	msg  string
}

func (e *parseError) Error() string { return e.msg }

type xnode struct {
	name  string
	text  []byte
	kids  []*xnode
	isNil bool
}

// child is the first child element with this (unqualified) name.
func (n *xnode) child(name string) *xnode {
	for _, k := range n.kids {
		if k.name == name {
			return k
		}
	}
	return nil
}

func (n *xnode) children(name string) []*xnode {
	var out []*xnode
	for _, k := range n.kids {
		if k.name == name {
			out = append(out, k)
		}
	}
	return out
}

// parseTree reads an XML document into a tree. Like the lxml based xsdata
// handler it is lenient: a document that breaks off or has mismatched tags
// keeps what was read up to that point. Only a document without any element
// is an error.
func parseTree(b []byte) (*xnode, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	d := xml.NewDecoder(bytes.NewReader(b))
	d.Strict = false
	d.CharsetReader = func(label string, _ io.Reader) (io.Reader, error) {
		return nil, fmt.Errorf("unsupported XML encoding %q", label)
	}
	var root *xnode
	var stack []*xnode
loop:
	for {
		tok, err := d.Token()
		if err != nil {
			if root == nil {
				return nil, &parseError{kindParser, err.Error()}
			}
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &xnode{name: t.Name.Local}
			if t.Name.Space != "" {
				// Qualified children never match the unqualified fields.
				n.name = "{" + t.Name.Space + "}" + t.Name.Local
			}
			for _, a := range t.Attr {
				if a.Name.Local == "nil" && (a.Name.Space == xsiNS || a.Name.Space == "xsi") && strings.TrimSpace(a.Value) == "true" {
					n.isNil = true
				}
			}
			if len(stack) == 0 {
				root = n
			} else {
				p := stack[len(stack)-1]
				p.kids = append(p.kids, n)
			}
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 0 {
				break loop
			}
		case xml.CharData:
			if len(stack) > 0 {
				top := stack[len(stack)-1]
				top.text = append(top.text, t...)
			}
		}
	}
	if root == nil {
		return nil, &parseError{kindParser, "document has no root element"}
	}
	return root, nil
}

// dec builds one dataclass, remembering the first failure.
type dec struct{ err error }

func (d *dec) fail(kind parseKind, format string, a ...any) {
	if d.err == nil {
		d.err = &parseError{kind, fmt.Sprintf(format, a...)}
	}
}

// field returns the element of a field, nil when it is absent (a TypeError
// when the field has no default).
func (d *dec) field(n *xnode, cls, name string, required bool) *xnode {
	c := n.child(name)
	if c == nil && required {
		d.fail(kindType, "%s.__init__() missing 1 required positional argument: '%s'", cls, name)
	}
	return c
}

// prim is the text of a primitive element; empty is true for an empty or
// xsi:nil element (xsdata hands None to the converter then).
func (d *dec) prim(c *xnode, cls, name string) (text string, empty bool) {
	if len(c.kids) > 0 {
		d.fail(kindContext, "Primitive node doesn't support child nodes! (%s.%s)", cls, name)
	}
	if c.isNil || len(c.text) == 0 {
		return "", true
	}
	return string(c.text), false
}

// str is a str field: "" when absent (default "") or empty.
func (d *dec) str(n *xnode, cls, name string, required bool) string {
	c := d.field(n, cls, name, required)
	if c == nil {
		return ""
	}
	t, _ := d.prim(c, cls, name)
	return t
}

// optStr is an Optional[str] field: nil when absent or empty.
func (d *dec) optStr(n *xnode, cls, name string, required bool) *string {
	c := d.field(n, cls, name, required)
	if c == nil {
		return nil
	}
	t, empty := d.prim(c, cls, name)
	if empty {
		return nil
	}
	return &t
}

func (d *dec) convInt(t, cls, name string) int64 {
	v, ok := pyInt(t)
	if !ok {
		d.fail(kindType, "Failed to convert value for `%s.%s`: `%s` is not a valid `int`", cls, name, t)
	}
	return v
}

// Blank values: for an empty (or xsi:nil) element xsdata hands None to the
// converter, which returns the field default; a field that is not nillable
// and has no default (a required one) or a None default then gets "" instead
// (PrimitiveNode.bind). The reader passed that "" on: MySQL refused it in an
// integer or boolean column and the string formatting of chart levels used
// it as is. The decoders below report such a value as blank (with the zero
// value, which is falsy like "").

// intv is an int field (def when absent or, with a default, empty).
func (d *dec) intv(n *xnode, cls, name string, required bool, def int64) int64 {
	v, _ := d.intB(n, cls, name, required, def)
	return v
}

// intB is intv that also reports a blank ("") value: a required field
// whose element is empty.
func (d *dec) intB(n *xnode, cls, name string, required bool, def int64) (int64, bool) {
	c := d.field(n, cls, name, required)
	if c == nil {
		return def, false
	}
	t, empty := d.prim(c, cls, name)
	if empty {
		return def, required
	}
	return d.convInt(t, cls, name), false
}

// optInt is a nillable Optional[int] field (nil when absent or empty).
func (d *dec) optInt(n *xnode, cls, name string, required bool) *int64 {
	v, _ := d.optIntB(n, cls, name, required)
	return v
}

// optIntB is an Optional[int] field with default None that is not
// nillable: nil when absent, nil and blank ("") when empty.
func (d *dec) optIntB(n *xnode, cls, name string, required bool) (*int64, bool) {
	c := d.field(n, cls, name, required)
	if c == nil {
		return nil, false
	}
	t, empty := d.prim(c, cls, name)
	if empty {
		return nil, true
	}
	v := d.convInt(t, cls, name)
	return &v, false
}

// boolv is a bool field; xsdata accepts true/false/1/0.
func (d *dec) boolv(n *xnode, cls, name string, required bool, def bool) bool {
	v, _ := d.boolB(n, cls, name, required, def)
	return v
}

// boolB is boolv that also reports a blank ("") value, as intB.
func (d *dec) boolB(n *xnode, cls, name string, required bool, def bool) (bool, bool) {
	c := d.field(n, cls, name, required)
	if c == nil {
		return def, false
	}
	t, empty := d.prim(c, cls, name)
	if empty {
		return def, required
	}
	switch strings.TrimSpace(t) {
	case "true", "1":
		return true, false
	case "false", "0":
		return false, false
	}
	d.fail(kindType, "Failed to convert value for `%s.%s`: `%s` is not a valid `bool`", cls, name, t)
	return def, false
}

// stringID is the StringID dataclass.
type stringID struct {
	ID   *int64
	Str  *string
	Data *string
}

func (d *dec) parseStringID(c *xnode) stringID {
	const cls = "StringID"
	return stringID{
		ID:   d.optInt(c, cls, "id", false),
		Str:  d.optStr(c, cls, "str", false),
		Data: d.optStr(c, cls, "data", false),
	}
}

// stringID is a StringID field (an empty StringID when absent).
func (d *dec) stringID(n *xnode, cls, name string, required bool) stringID {
	c := d.field(n, cls, name, required)
	if c == nil {
		return stringID{}
	}
	return d.parseStringID(c)
}

// optStringID is an Optional[StringID] field with default None.
func (d *dec) optStringID(n *xnode, cls, name string) *stringID {
	c := d.field(n, cls, name, false)
	if c == nil {
		return nil
	}
	s := d.parseStringID(c)
	return &s
}

// imagePath is an ImagePath field: its path element is a required str.
func (d *dec) imagePath(n *xnode, cls, name string, required bool) string {
	c := d.field(n, cls, name, required)
	if c == nil {
		return ""
	}
	return d.str(c, "ImagePath", "path", true)
}

// imagePathOptional is an ImagePathOptional field: present reports whether
// the element exists, path is its required but nillable path.
func (d *dec) imagePathOptional(n *xnode, cls, name string, required bool) (present bool, path *string) {
	c := d.field(n, cls, name, required)
	if c == nil {
		return false, nil
	}
	return true, d.optStr(c, "ImagePathOptional", "path", true)
}

// blankCol keeps the first column (in insert order) whose value is blank:
// Python inserted "" there, which the database refused, so that row was
// never written.
func blankCol(cur string, blank bool, col string) string {
	if cur == "" && blank {
		return col
	}
	return cur
}

// pyInt is int(str): surrounding whitespace, a sign and single underscores
// between digits are allowed.
func pyInt(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	digits := s
	if digits[0] == '+' || digits[0] == '-' {
		digits = digits[1:]
	}
	if digits == "" || digits[0] == '_' || digits[len(digits)-1] == '_' || strings.Contains(digits, "__") {
		return 0, false
	}
	for _, r := range digits {
		if (r < '0' || r > '9') && r != '_' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(strings.ReplaceAll(s, "_", ""), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

type eventData struct {
	Name           stringID
	SubstancesType int64
}

func parseEvent(n *xnode) (*eventData, error) {
	const cls = "EventData"
	d := &dec{}
	e := &eventData{}
	d.str(n, cls, "dataName", false)
	e.Name = d.stringID(n, cls, "name", false)
	d.optStr(n, cls, "text", false)
	d.stringID(n, cls, "ddsBannerName", false)
	d.intv(n, cls, "periodDispType", false, 0)
	d.intv(n, cls, "priority", false, 0)
	if s := d.field(n, cls, "substances", false); s != nil {
		e.SubstancesType = d.intv(s, "EventSubstance", "type", false, 0)
	}
	d.optStringID(n, cls, "netOpenName")
	d.boolv(n, cls, "alwaysOpen", false, false)
	d.boolv(n, cls, "teamOnly", false, false)
	d.boolv(n, cls, "isKop", false, false)
	return e, d.err
}

type musicFumenData struct {
	Type       stringID
	Enable     bool
	Level      int64
	LevelDecim int64
	// LevelBlank and LevelDecimBlank: level / levelDecimal were "".
	LevelBlank, LevelDecimBlank bool
}

type musicData struct {
	Name             stringID
	ArtistName       stringID
	Genres           []stringID
	JacketFile       string
	Fumens           []musicFumenData
	WorldsEndTagName *stringID
	StarDifType      *int64
	StarDifTypeBlank bool // starDifType was ""
}

func parseMusic(n *xnode) (*musicData, error) {
	const cls = "MusicData"
	d := &dec{}
	m := &musicData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "releaseTagName", true)
	d.stringID(n, cls, "netOpenName", true)
	d.intv(n, cls, "exType", true, 0)
	m.Name = d.stringID(n, cls, "name", true)
	d.str(n, cls, "sortName", true)
	m.ArtistName = d.stringID(n, cls, "artistName", true)
	if g := d.field(n, cls, "genreNames", true); g != nil {
		if l := d.field(g, "StringIDList", "list", true); l != nil {
			items := l.children("StringID")
			if len(items) == 0 {
				d.fail(kindType, "StringIDs.__init__() missing 1 required positional argument: 'items'")
			}
			for _, it := range items {
				m.Genres = append(m.Genres, d.parseStringID(it))
			}
		}
	}
	m.JacketFile = d.imagePath(n, cls, "jaketFile", true)
	d.boolv(n, cls, "firstLock", true, false)
	d.intv(n, cls, "priority", true, 0)
	d.stringID(n, cls, "cueFileName", true)
	d.stringID(n, cls, "stageName", true)
	if f := d.field(n, cls, "fumens", true); f != nil {
		items := f.children("MusicFumenData")
		if len(items) == 0 {
			d.fail(kindType, "MusicFumens.__init__() missing 1 required positional argument: 'fumens'")
		}
		for _, it := range items {
			const fc = "MusicFumenData"
			var fd musicFumenData
			fd.Type = d.stringID(it, fc, "type", true)
			fd.Enable = d.boolv(it, fc, "enable", true, false)
			d.imagePathOptional(it, fc, "file", true)
			fd.Level, fd.LevelBlank = d.intB(it, fc, "level", true, 0)
			fd.LevelDecim, fd.LevelDecimBlank = d.intB(it, fc, "levelDecimal", true, 0)
			d.optStr(it, fc, "notesDesigner", true)
			d.intv(it, fc, "defaultBpm", true, 0)
			m.Fumens = append(m.Fumens, fd)
		}
	}
	d.boolv(n, cls, "disableFlag", false, false)
	d.boolv(n, cls, "enableUltima", false, false)
	d.boolv(n, cls, "isGiftMusic", false, false)
	d.optStr(n, cls, "releaseDate", false)
	d.optStringID(n, cls, "rightsInfoName")
	d.optStringID(n, cls, "musicLableID")
	d.optStringID(n, cls, "worksName")
	d.optStringID(n, cls, "labelName")
	d.optInt(n, cls, "previewStartTime", false)
	d.optInt(n, cls, "previewEndTime", false)
	m.WorldsEndTagName = d.optStringID(n, cls, "worldsEndTagName")
	m.StarDifType, m.StarDifTypeBlank = d.optIntB(n, cls, "starDifType", false)
	return m, d.err
}

// plateLikeData is NamePlateData, SystemVoiceData and MapIconData, which
// share their shape (SystemVoiceData adds a required cue).
type plateLikeData struct {
	Name        stringID
	SortName    string
	Image       string
	ExplainText string
}

func parsePlateLike(n *xnode, cls string, hasCue bool) (*plateLikeData, error) {
	d := &dec{}
	p := &plateLikeData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "netOpenName", true)
	p.Name = d.stringID(n, cls, "name", true)
	p.SortName = d.str(n, cls, "sortName", true)
	if hasCue {
		d.stringID(n, cls, "cue", true)
	}
	p.Image = d.imagePath(n, cls, "image", true)
	d.boolv(n, cls, "defaultHave", true, false)
	p.ExplainText = d.str(n, cls, "explainText", true)
	d.intv(n, cls, "priority", true, 0)
	d.boolv(n, cls, "disableFlag", false, false)
	return p, d.err
}

type trophyData struct {
	Name        stringID
	ExplainText string
	RareType    int64
	ImagePath   *string // None when image or image.path is None
	Blank       string  // a written column whose value was "" (see blankCol)
}

func parseTrophy(n *xnode) (*trophyData, error) {
	const cls = "TrophyData"
	d := &dec{}
	t := &trophyData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "netOpenName", true)
	t.Name = d.stringID(n, cls, "name", true)
	t.ExplainText = d.str(n, cls, "explainText", true)
	d.boolv(n, cls, "defaultHave", true, false)
	var blank bool
	t.RareType, blank = d.intB(n, cls, "rareType", true, 0)
	t.Blank = blankCol(t.Blank, blank, "rareType")
	d.intv(n, cls, "priority", true, 0)
	_, t.ImagePath = d.imagePathOptional(n, cls, "image", false)
	d.boolv(n, cls, "disableFlag", false, false)
	return t, d.err
}

type charaData struct {
	Name            stringID
	SortName        string
	Works           stringID
	IllustratorName stringID
	RareType        int64
	DefaultImages   stringID
}

func parseChara(n *xnode) (*charaData, error) {
	const cls = "CharaData"
	d := &dec{}
	c := &charaData{}
	d.str(n, cls, "dataName", false)
	d.stringID(n, cls, "releaseTagName", false)
	d.stringID(n, cls, "netOpenName", false)
	c.Name = d.stringID(n, cls, "name", false)
	d.optStr(n, cls, "explainText", false)
	c.SortName = d.str(n, cls, "sortName", false)
	c.Works = d.stringID(n, cls, "works", false)
	c.IllustratorName = d.stringID(n, cls, "illustratorName", false)
	d.boolv(n, cls, "defaultHave", false, false)
	c.RareType = d.intv(n, cls, "rareType", false, 0)
	c.DefaultImages = d.stringID(n, cls, "defaultImages", false)
	d.boolv(n, cls, "disableFlag", false, false)
	return c, d.err
}

type ddsImageData struct {
	DDSFile1 string
}

func parseDDSImage(n *xnode) (*ddsImageData, error) {
	const cls = "DDSImageData"
	d := &dec{}
	x := &ddsImageData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "name", true)
	d.imagePath(n, cls, "ddsFile0", true)
	x.DDSFile1 = d.imagePath(n, cls, "ddsFile1", true)
	d.imagePath(n, cls, "ddsFile2", true)
	d.optStringID(n, cls, "netOpenName")
	return x, d.err
}

type skillData struct {
	Name         stringID
	Category     stringID
	SkillVersion *int64
	Blank        string // a written column whose value was "" (see blankCol)
}

func parseSkill(n *xnode) (*skillData, error) {
	const cls = "SkillData"
	d := &dec{}
	s := &skillData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "netOpenName", true)
	s.Name = d.stringID(n, cls, "name", true)
	d.boolv(n, cls, "defaultHave", true, false)
	s.Category = d.stringID(n, cls, "category", true)
	d.imagePath(n, cls, "infoTxtFile", true)
	d.optStr(n, cls, "seedName", false)
	var blank bool
	s.SkillVersion, blank = d.optIntB(n, cls, "skillVersion", false)
	s.Blank = blankCol(s.Blank, blank, "skillVersion")
	d.boolv(n, cls, "disableFlag", false, false)
	return s, d.err
}

type ticketData struct {
	Name        stringID
	Type        int64
	Target      int64
	ExplainText string
	StockMaxNum int64
}

func parseTicket(n *xnode) (*ticketData, error) {
	const cls = "TicketData"
	d := &dec{}
	t := &ticketData{}
	d.str(n, cls, "dataName", false)
	t.Name = d.stringID(n, cls, "name", false)
	t.Type = d.intv(n, cls, "type", false, 0)
	t.Target = d.intv(n, cls, "target", false, 0)
	t.ExplainText = d.str(n, cls, "explainText", false)
	t.StockMaxNum = d.intv(n, cls, "stockMaxNum", false, 0)
	d.intv(n, cls, "chargeBonus", false, 0)
	d.intv(n, cls, "chargeBonusTeam", false, 0)
	for _, f := range []string{"chargeBonusAvatar", "playRewardPoint", "numChargeCredit",
		"battlePointCoefMonthly", "battlePointCoefEmperor", "addPlayUnlockChallenge"} {
		d.optInt(n, cls, f, false)
	}
	return t, d.err
}

type loginBonusPresetData struct {
	Name         stringID
	DisableFlag  bool
	InfoBonusIDs []stringID // infos.items[*].login_bonus_name
}

func parseLoginBonusPreset(n *xnode) (*loginBonusPresetData, error) {
	const cls = "LoginBonusPresetData"
	d := &dec{}
	p := &loginBonusPresetData{}
	p.Name = d.stringID(n, cls, "name", true)
	d.str(n, cls, "dataName", false)
	p.DisableFlag = d.boolv(n, cls, "disableFlag", false, false)
	if infos := d.field(n, cls, "infos", false); infos != nil {
		for _, it := range infos.children("LoginBonusDataInfo") {
			p.InfoBonusIDs = append(p.InfoBonusIDs, d.stringID(it, "LoginBonusDataInfo", "loginBonusName", true))
		}
	}
	return p, d.err
}

type loginBonusData struct {
	Present                stringID
	ItemNum                int64
	NeedLoginDayCount      int64
	LoginBonusCategoryType int64
	Blank                  string // a written column whose value was "" (see blankCol)
}

func parseLoginBonus(n *xnode) (*loginBonusData, error) {
	const cls = "LoginBonusData"
	d := &dec{}
	b := &loginBonusData{}
	d.stringID(n, cls, "name", true)
	b.Present = d.stringID(n, cls, "present", true)
	var blank bool
	b.ItemNum, blank = d.intB(n, cls, "itemNum", true, 0)
	b.Blank = blankCol(b.Blank, blank, "itemNum")
	b.NeedLoginDayCount, blank = d.intB(n, cls, "needLoginDayCount", true, 0)
	b.Blank = blankCol(b.Blank, blank, "needLoginDayCount")
	b.LoginBonusCategoryType, blank = d.intB(n, cls, "loginBonusCategoryType", true, 0)
	b.Blank = blankCol(b.Blank, blank, "loginBonusCategoryType")
	d.str(n, cls, "dataName", false)
	d.boolv(n, cls, "disableFlag", false, false)
	return b, d.err
}

type chargeItemData struct {
	Name           stringID
	ExpirationDays int64
	ConsumeType    int64
	SellingAppeal  bool
	Blank          string // a written column whose value was "" (see blankCol)
}

func parseChargeItem(n *xnode) (*chargeItemData, error) {
	const cls = "ChargeItemData"
	d := &dec{}
	c := &chargeItemData{}
	c.Name = d.stringID(n, cls, "name", true)
	d.intv(n, cls, "type", true, 0)
	var blank bool
	c.ExpirationDays, blank = d.intB(n, cls, "expirationDays", true, 0)
	c.Blank = blankCol(c.Blank, blank, "expirationDays")
	c.ConsumeType, blank = d.intB(n, cls, "consumeType", true, 0)
	c.Blank = blankCol(c.Blank, blank, "consumeType")
	d.boolv(n, cls, "forceUse", true, false)
	c.SellingAppeal, blank = d.boolB(n, cls, "sellingAppeal", true, false)
	c.Blank = blankCol(c.Blank, blank, "sellingAppeal")
	d.str(n, cls, "dataName", false)
	d.stringID(n, cls, "timeTableName", false)
	// substances defaults to ChargeItemSubstance(), whose type has no
	// default: a ChargeItem.xml without substances/type raised TypeError.
	s := d.field(n, cls, "substances", false)
	if s == nil {
		d.fail(kindType, "ChargeItemSubstance.__init__() missing 1 required positional argument: 'type'")
	} else {
		const sc = "ChargeItemSubstance"
		d.intv(s, sc, "type", true, 0)
		if dm := d.field(s, sc, "dummy", false); dm != nil {
			d.intv(dm, "ChargeItemSubstanceDummy", "dummy", false, 0)
		}
		if tk := d.field(s, sc, "ticket", false); tk != nil {
			d.stringID(tk, "ChargeItemSubstanceTicket", "ticketName", false)
		}
	}
	return c, d.err
}

type avatarAccessoryData struct {
	Name     stringID
	Category int64
	Image    string
	Texture  string
	Blank    string // a written column whose value was "" (see blankCol)
}

func parseAvatarAccessory(n *xnode) (*avatarAccessoryData, error) {
	const cls = "AvatarAccessoryData"
	d := &dec{}
	a := &avatarAccessoryData{}
	a.Name = d.stringID(n, cls, "name", true)
	var blank bool
	a.Category, blank = d.intB(n, cls, "category", true, 0)
	a.Blank = blankCol(a.Blank, blank, "category")
	a.Image = d.imagePath(n, cls, "image", true)
	a.Texture = d.imagePath(n, cls, "texture", true)
	d.str(n, cls, "dataName", false)
	d.stringID(n, cls, "netOpenName", false)
	d.boolv(n, cls, "disableFlag", false, false)
	d.str(n, cls, "sortName", false)
	d.boolv(n, cls, "defaultHave", false, false)
	d.str(n, cls, "explainText", false)
	d.intv(n, cls, "priority", false, 0)
	return a, d.err
}

type stageData struct {
	Name  stringID
	Image string
}

func parseStage(n *xnode) (*stageData, error) {
	const cls = "StageData"
	d := &dec{}
	s := &stageData{}
	d.str(n, cls, "dataName", true)
	d.stringID(n, cls, "netOpenName", true)
	d.stringID(n, cls, "releaseTagName", true)
	s.Name = d.stringID(n, cls, "name", true)
	d.stringID(n, cls, "notesFieldLine", true)
	d.imagePath(n, cls, "notesFieldFile", true)
	d.imagePath(n, cls, "baseFile", true)
	d.imagePathOptional(n, cls, "objectFile", true)
	d.boolv(n, cls, "defaultHave", true, false)
	s.Image = d.imagePath(n, cls, "image", true)
	d.boolv(n, cls, "enablePlate", true, false)
	d.optStr(n, cls, "sortName", true)
	d.intv(n, cls, "priority", true, 0)
	d.boolv(n, cls, "disableFlag", false, false)
	return s, d.err
}
