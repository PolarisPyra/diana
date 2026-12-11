package unity

import (
	"fmt"
	"image"
)

// ObjectInfo describes an object for listings and tests.
type ObjectInfo struct {
	File    string
	PathID  int64
	ClassID int32
}

// Info returns the object's file name, path id and class id.
func (o *Object) Info() ObjectInfo { return ObjectInfo{o.File.Name, o.PathID, o.ClassID} }

var modeNames = [...]string{modeRGBA: "RGBA", modeRGB: "RGB", modeL: "L", modeLA: "LA"}

// DecodeForTest decodes a Texture2D (flipped, as Texture2D.image) or a
// Sprite and also returns the Pillow mode UnityPy's image would have; the
// differential tests compare both.
func DecodeForTest(o *Object) (mode string, img *image.NRGBA, err error) {
	var im *pimage
	switch o.ClassID {
	case ClassTexture2D:
		im, err = textureImage(o, true)
	case ClassSprite:
		im, err = o.File.env.spriteImage(o)
	default:
		return "", nil, fmt.Errorf("class %d is not an image", o.ClassID)
	}
	if err != nil {
		return "", nil, err
	}
	return modeNames[im.mode], im.NRGBA(), nil
}

// ParseImageDataForTest is parseImageData for the differential tests.
func ParseImageDataForTest(data []byte, width, height, format int) (mode string, img *image.NRGBA, err error) {
	im, err := parseImageData(data, width, height, format, true)
	if err != nil {
		return "", nil, err
	}
	return modeNames[im.mode], im.NRGBA(), nil
}
