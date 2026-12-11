package unity

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// tpk.json.gz holds the parts of UnityPy's type tree package that the
// readers need (tools/unitytpk/gen_tpk.py): the common strings of blob type
// trees and the release type trees of Texture2D, Sprite and SpriteAtlas.
//
//go:embed tpk.json.gz
var tpkGz []byte

type tpkData struct {
	Common  []string              `json:"common"`
	Classes map[string][][2]int64 `json:"classes"`
	Trees   [][][]any             `json:"trees"`
}

var (
	tpkOnce   sync.Once
	tpk       tpkData
	tpkErr    error
	commonStr map[uint32]string
)

func loadTPK() {
	tpkOnce.Do(func() {
		zr, err := gzip.NewReader(bytes.NewReader(tpkGz))
		if err != nil {
			tpkErr = err
			return
		}
		b, err := io.ReadAll(zr)
		if err != nil {
			tpkErr = err
			return
		}
		if err := json.Unmarshal(b, &tpk); err != nil {
			tpkErr = err
			return
		}
		commonStr = map[uint32]string{}
		off := uint32(0)
		for _, s := range tpk.Common {
			commonStr[off] = s
			off += uint32(len(s)) + 1
		}
	})
	if tpkErr != nil {
		panic("unity: bad embedded tpk.json.gz: " + tpkErr.Error())
	}
}

// commonString resolves an offset into Unity's common string table; unknown
// offsets become the number itself, as in UnityPy.
func commonString(off uint32) string {
	loadTPK()
	if s, ok := commonStr[off]; ok {
		return s
	}
	return fmt.Sprint(off)
}

// unityVersion packs a version tuple like UnityPy's UnityVersion.fromList.
func unityVersion(v []int) uint64 {
	var p [4]uint64
	for i := 0; i < len(v) && i < 4; i++ {
		p[i] = uint64(v[i])
	}
	return p[0]<<48 | p[1]<<32 | p[2]<<16 | p[3]
}

var (
	tpkNodes   = map[int]*Node{}
	tpkNodesMu sync.Mutex
)

// tpkNode is Tpk.get_typetree_node for the classes in the embedded data.
func tpkNode(classID int32, version []int) (*Node, error) {
	loadTPK()
	versions, ok := tpk.Classes[fmt.Sprint(classID)]
	if !ok {
		return nil, fmt.Errorf("no type tree for class %d (the file has no type trees and the class is not one the readers use)", classID)
	}
	exact := unityVersion(version)
	ref := int64(-2) // -2: no entry at or below the version; -3: an entry without a class
	for _, v := range versions {
		if exact >= uint64(v[0]) {
			ref = v[1]
		} else {
			break
		}
	}
	if ref == -2 || ref == -3 {
		return nil, fmt.Errorf("could not find exact version for class %d", classID)
	}
	if ref < 0 {
		return nil, fmt.Errorf("class %d has no release type tree for version %v", classID, version)
	}
	tpkNodesMu.Lock()
	defer tpkNodesMu.Unlock()
	if n, ok := tpkNodes[int(ref)]; ok {
		return n, nil
	}
	var nodes []*Node
	for _, e := range tpk.Trees[ref] {
		nodes = append(nodes, &Node{
			Level:    int(e[0].(float64)),
			Type:     e[1].(string),
			Name:     e[2].(string),
			ByteSize: int32(e[3].(float64)),
			Version:  int32(e[4].(float64)),
			MetaFlag: int32(e[5].(float64)),
		})
	}
	var n *Node
	err := func() (err error) {
		defer catch(&err)
		n = buildTree(nodes)
		return nil
	}()
	if err != nil {
		return nil, err
	}
	tpkNodes[int(ref)] = n
	return n, nil
}
