package unity

import (
	"fmt"
	"image"
	"math"
	"math/big"
	"reflect"
)

// SpriteImage renders a Sprite the way UnityPy's Sprite.image
// (SpriteHelper.get_image_from_sprite) does.
func SpriteImage(o *Object) (*image.NRGBA, error) {
	im, err := o.File.env.spriteImage(o)
	if err != nil {
		return nil, fmt.Errorf("Sprite %d: %w", o.PathID, err)
	}
	return im.NRGBA(), nil
}

func (e *Env) spriteImage(o *Object) (im *pimage, err error) {
	if o.ClassID != ClassSprite {
		return nil, fmt.Errorf("object %d is class %d, not a Sprite", o.PathID, o.ClassID)
	}
	sprite, err := o.Read()
	if err != nil {
		return nil, err
	}
	defer catch(&err)

	// find the atlas
	var atlas map[string]any
	atlasFile := o.File
	if _, ok := sprite["m_SpriteAtlas"]; ok && fPPtr(sprite, "m_SpriteAtlas").pathID != 0 {
		p := fPPtr(sprite, "m_SpriteAtlas")
		ao, err := o.File.resolve(p.fileID, p.pathID)
		if err != nil {
			return nil, err
		}
		if atlas, err = ao.Read(); err != nil {
			return nil, err
		}
		atlasFile = ao.File
	} else if tags, ok := sprite["m_AtlasTags"].([]any); ok && len(tags) > 0 {
		for _, ao := range o.File.objects {
			if ao.ClassID != ClassSpriteAtlas {
				continue
			}
			a, err := ao.Read()
			if err != nil {
				return nil, err
			}
			if name, _ := a["m_Name"].(string); name == tags[0] {
				atlas = a
				break
			}
		}
	}

	data := fMap(sprite, "m_RD")
	if atlas != nil {
		key := field(sprite, "m_RenderDataKey")
		var found map[string]any
		for _, kv := range fList(atlas, "m_RenderDataMap") {
			pair, ok := kv.([2]any)
			if !ok {
				fail("bad m_RenderDataMap entry")
			}
			if reflect.DeepEqual(pair[0], key) {
				found, _ = pair[1].(map[string]any)
				if found == nil {
					fail("SpriteAtlasData not found!")
				}
				break
			}
		}
		if found == nil {
			fail("StopIteration: sprite not found in its atlas")
		}
		data = found
	} else {
		atlasFile = o.File
	}

	tex := fPPtr(data, "texture")
	alpha := fPPtr(data, "alphaTexture")
	rect := fMap(data, "textureRect")
	settings := fInt(data, "settingsRaw")

	original, err := e.spriteTexture(atlasFile, tex, alpha)
	if err != nil {
		return nil, err
	}
	rx, ry := fFloat(rect, "x"), fFloat(rect, "y")
	img := original.crop(rx, ry, rx+fFloat(rect, "width"), ry+fFloat(rect, "height"))

	if settings&1 != 0 {
		switch (settings >> 2) & 0xF {
		case 1:
			img = img.flipLeftRight()
		case 2:
			img = img.flipTopBottom()
		case 3:
			img = img.rotate180()
		case 4:
			img = img.rotate270()
		}
	}
	if (settings>>1)&1 == 0 { // kSPMTight
		mesh := processSpriteMesh(fMap(sprite, "m_RD"), o.File.version)
		if mesh.hasUV() {
			img = renderSpriteMesh(fFloat(sprite, "m_PixelsToUnits"), mesh, original)
		} else {
			img = maskSprite(fFloat(sprite, "m_PixelsToUnits"), mesh, img)
		}
	}
	return img.flipTopBottom(), nil
}

// spriteTexture is SpriteHelper.get_image: the texture (with the alpha
// texture's first band as alpha), decoded unflipped and cached.
func (e *Env) spriteTexture(sf *SerializedFile, tex, alpha pptr) (*pimage, error) {
	to, err := sf.resolve(tex.fileID, tex.pathID)
	if err != nil {
		return nil, err
	}
	var ao *Object
	if alpha.pathID != 0 {
		if ao, err = sf.resolve(alpha.fileID, alpha.pathID); err != nil {
			return nil, err
		}
	}
	key := [2]*Object{to, ao}
	if im, ok := e.spriteTextures[key]; ok {
		return im, nil
	}
	im, err := textureImage(to, false)
	if err != nil {
		return nil, err
	}
	if ao != nil {
		a, err := textureImage(ao, false)
		if err != nil {
			return nil, err
		}
		im = mergeAlpha(im, a)
	}
	if e.spriteTextures == nil {
		e.spriteTextures = map[[2]*Object]*pimage{}
	}
	e.spriteTextures[key] = im
	return im, nil
}

// hasUV is "mesh.m_UV0 and any(u or v for u, v in mesh.m_UV0)".
func (m *spriteMesh) hasUV() bool {
	for _, uv := range m.uv0 {
		if len(uv) != 2 {
			fail("too many values to unpack (expected 2)")
		}
		if uv[0] != 0 || uv[1] != 0 || math.IsNaN(uv[0]) || math.IsNaN(uv[1]) {
			return true
		}
	}
	return false
}

func checkTriangle(t []int, n int) {
	if len(t) != 3 {
		fail("not enough values to unpack (expected 3, got %d)", len(t))
	}
	for _, i := range t {
		if i >= n {
			fail("list index out of range")
		}
	}
}

// maskSprite is SpriteHelper.mask_sprite.
func maskSprite(ptu float64, mesh *spriteMesh, img *pimage) *pimage {
	pos := mesh.vertices
	if len(pos) == 0 {
		fail("No vertices found in sprite mesh!")
	}
	for _, p := range pos {
		if len(p) != 3 {
			fail("vertices are not 3D")
		}
	}
	minX, minY := pos[0][0], pos[0][1]
	for _, p := range pos[1:] {
		minX = pyMin(minX, p[0])
		minY = pyMin(minY, p[1])
	}
	pts := make([][2]float64, len(pos))
	for i, p := range pos {
		pts[i] = [2]float64{float64(p[0]-minX) * ptu, float64(p[1]-minY) * ptu}
	}
	mask := newMask(img.w, img.h)
	for _, sub := range mesh.triangles() {
		for _, t := range sub {
			checkTriangle(t, len(pts))
		}
	}
	for _, sub := range mesh.triangles() {
		for _, t := range sub {
			mask.polygon([][2]float64{pts[t[0]], pts[t[1]], pts[t[2]]}, 1)
		}
	}
	if img.mode == modeRGBA {
		return img.compositeOnZero(mask)
	}
	return img.putAlpha(mask)
}

// pyMin and pyMax are Python's min and max of two numbers (the first wins
// unless the second compares strictly smaller or larger).
func pyMin(a, b float64) float64 {
	if b < a {
		return b
	}
	return a
}

func pyMax(a, b float64) float64 {
	if b > a {
		return b
	}
	return a
}

func pyRound(v float64) int {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		fail("cannot convert float %v to integer", v)
	}
	return roundHalfEven(v)
}

// renderSpriteMesh is SpriteHelper.render_sprite_mesh: the first submesh's
// triangles are copied from the texture by their UVs.
func renderSpriteMesh(ptu float64, mesh *spriteMesh, texture *pimage) *pimage {
	subs := mesh.triangles()
	if len(subs) == 0 {
		fail("No triangles found in mesh!")
	}
	tris := subs[0]
	pos := mesh.vertices
	if len(pos) == 0 {
		// Python moves on to the next submesh, which has the same (missing)
		// positions, and ends with this error
		fail("No triangles found in mesh!")
	}
	for _, p := range pos {
		if len(p) < 3 {
			fail("tuple index out of range")
		}
	}
	// drop the axis that has only one value, looking from z down to x
	axis := -1
	for i := 2; i >= 0; i-- {
		same := true
		for _, p := range pos[1:] {
			if p[i] != pos[0][i] {
				same = false
				break
			}
		}
		if same {
			axis = i
			break
		}
	}
	if axis < 0 {
		fail("Can't process 3d sprites!")
	}
	keep := []int{0, 1, 2}
	keep = append(keep[:axis], keep[axis+1:]...)
	xs := make([]float64, len(pos))
	ys := make([]float64, len(pos))
	for i, p := range pos {
		xs[i], ys[i] = p[keep[0]], p[keep[1]]
	}
	xMin, yMin, xMax, yMax := xs[0], ys[0], xs[0], ys[0]
	for i := 1; i < len(pos); i++ {
		xMin, xMax = pyMin(xMin, xs[i]), pyMax(xMax, xs[i])
		yMin, yMax = pyMin(yMin, ys[i]), pyMax(yMax, ys[i])
	}
	posAbs := make([][2]int, len(pos))
	for i := range pos {
		posAbs[i] = [2]int{pyRound(float64(xs[i]-xMin) * ptu), pyRound(float64(ys[i]-yMin) * ptu)}
	}
	uvAbs := make([][2]int, len(mesh.uv0))
	for i, uv := range mesh.uv0 {
		if len(uv) != 2 {
			fail("too many values to unpack (expected 2)")
		}
		uvAbs[i] = [2]int{pyRound(uv[0] * float64(texture.w)), pyRound(uv[1] * float64(texture.h))}
	}
	w, h := pyRound(float64(xMax-xMin)*ptu), pyRound(float64(yMax-yMin)*ptu)
	if w > 1<<15 || h > 1<<15 {
		fail("sprite size %dx%d is too large", w, h)
	}
	out := newPImage(texture.mode, w, h)
	for _, t := range tris {
		if len(t) != 3 {
			fail("not enough values to unpack (expected 3, got %d)", len(t))
		}
		var st, dt [3][2]int
		for k, i := range t {
			if i >= len(uvAbs) || i >= len(posAbs) {
				fail("list index out of range")
			}
			st[k], dt[k] = uvAbs[i], posAbs[i]
		}
		copyTriangle(texture, st, out, dt)
	}
	return out
}

// copyTriangle is SpriteHelper.copy_triangle.
func copyTriangle(src *pimage, st [3][2]int, dst *pimage, dt [3][2]int) {
	same := true
	for k := 1; k < 3; k++ {
		for c := 0; c < 2; c++ {
			if st[k][c]-st[0][c] != dt[k][c]-dt[0][c] {
				same = false
			}
		}
	}
	if same {
		ul := [2]int{min(st[0][0], st[1][0], st[2][0]), min(st[0][1], st[1][1], st[2][1])}
		lr := [2]int{max(st[0][0], st[1][0], st[2][0]), max(st[0][1], st[1][1], st[2][1])}
		part := src.crop(float64(ul[0]), float64(ul[1]), float64(lr[0]), float64(lr[1]))
		mask := newMask(part.w, part.h)
		var box [][2]float64
		for _, p := range st {
			box = append(box, [2]float64{float64(p[0] - ul[0]), float64(p[1] - ul[1])})
		}
		mask.polygon(box, 255)
		dst.paste(part, min(dt[0][0], dt[1][0], dt[2][0]), min(dt[0][1], dt[1][1], dt[2][1]), mask)
		return
	}
	m := [6][6]int64{}
	y := [6]int64{}
	for k := 0; k < 3; k++ {
		m[k] = [6]int64{int64(dt[k][0]), int64(dt[k][1]), 1, 0, 0, 0}
		m[k+3] = [6]int64{0, 0, 0, int64(dt[k][0]), int64(dt[k][1]), 1}
		y[k] = int64(st[k][0])
		y[k+3] = int64(st[k][1])
	}
	a := linalgSolve(m, y)
	transformed := src.transformAffine(dst.w, dst.h, a)
	mask := newMask(dst.w, dst.h)
	mask.polygon([][2]float64{
		{float64(dt[0][0]), float64(dt[0][1])},
		{float64(dt[1][0]), float64(dt[1][1])},
		{float64(dt[2][0]), float64(dt[2][1])},
	}, 255)
	dst.paste(transformed, 0, 0, mask)
}

// linalgSolve is SpriteHelper.linalg_solve, which UnityPy uses when numpy
// is missing (as in the Python reader's environment): M^-1 y with the
// inverse from cofactors. The matrix holds integers, so the determinants
// are exact and each inverse entry is the correctly rounded quotient, as
// Python's int / int gives; the products are then summed left to right.
func linalgSolve(m [6][6]int64, y [6]int64) [6]float64 {
	rows := make([][]*big.Int, 6)
	for i := range rows {
		rows[i] = make([]*big.Int, 6)
		for j := range rows[i] {
			rows[i][j] = big.NewInt(m[i][j])
		}
	}
	det := bigDet(rows)
	if det.Sign() == 0 {
		fail("division by zero")
	}
	var inv [6][6]float64
	for r := 0; r < 6; r++ {
		for c := 0; c < 6; c++ {
			cof := bigDet(minor(rows, r, c))
			if (r+c)%2 == 1 {
				cof.Neg(cof)
			}
			// transposed: inverse[c][r]
			f, _ := new(big.Rat).SetFrac(cof, det).Float64()
			inv[c][r] = f
		}
	}
	var out [6]float64
	for i := 0; i < 6; i++ {
		acc := 0.0
		for j := 0; j < 6; j++ {
			acc = float64(acc + float64(inv[i][j]*float64(y[j])))
		}
		out[i] = acc
	}
	return out
}

func minor(m [][]*big.Int, i, j int) [][]*big.Int {
	var out [][]*big.Int
	for r, row := range m {
		if r == i {
			continue
		}
		var nr []*big.Int
		for c, v := range row {
			if c != j {
				nr = append(nr, v)
			}
		}
		out = append(out, nr)
	}
	return out
}

// bigDet is get_matrix_determinant (cofactor expansion along the first
// row); with integers any exact method gives the same value.
func bigDet(m [][]*big.Int) *big.Int {
	if len(m) == 2 {
		a := new(big.Int).Mul(m[0][0], m[1][1])
		return a.Sub(a, new(big.Int).Mul(m[0][1], m[1][0]))
	}
	sum := new(big.Int)
	for c := range m {
		if m[0][c].Sign() == 0 {
			continue
		}
		t := new(big.Int).Mul(m[0][c], bigDet(minor(m, 0, c)))
		if c%2 == 1 {
			sum.Sub(sum, t)
		} else {
			sum.Add(sum, t)
		}
	}
	return sum
}
