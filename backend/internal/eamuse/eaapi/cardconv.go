package eaapi

import (
	"crypto/cipher"
	"crypto/des"
	"encoding/hex"
	"errors"
	"strings"
)

// CardAlphabet is the alphabet of 16-character Konami card ids.
const CardAlphabet = "0123456789ABCDEFGHJKLMNPRSTUWXYZ"

// ErrInvalidCard is returned for card UIDs that cannot be converted.
var ErrInvalidCard = errors.New("eaapi: invalid card")

func cardChecksum(data []byte) byte {
	chk := 0
	for i := 0; i < 15; i++ {
		chk += int(data[i]) * (i%3 + 1)
	}
	for chk > 31 {
		chk = chk>>5 + chk&31
	}
	return byte(chk)
}

// UIDToKonami converts a 16-hex-digit card UID (E004... for FeliCa/e-amusement
// pass, 0... for older cards) to the printed 16-character card id. key is the
// 24-byte card key from the config.
func UIDToKonami(uid string, key []byte) (string, error) {
	if len(uid) != 16 {
		return "", ErrInvalidCard
	}
	var cardType byte
	switch u := strings.ToUpper(uid); {
	case strings.HasPrefix(u, "E004"):
		cardType = 1
	case strings.HasPrefix(u, "0"):
		cardType = 2
	default:
		return "", ErrInvalidCard
	}
	kid, err := hex.DecodeString(uid)
	if err != nil || len(kid) != 8 {
		return "", ErrInvalidCard
	}
	for i, j := 0, 7; i < j; i, j = i+1, j-1 {
		kid[i], kid[j] = kid[j], kid[i]
	}
	if len(key) != 24 {
		return "", errors.New("eaapi: card key must be 24 bytes")
	}
	k := make([]byte, 24)
	for i, b := range key {
		k[i] = b * 2
	}
	block, err := des.NewTripleDESCipher(k)
	if err != nil {
		return "", err
	}
	enc := make([]byte, 8)
	cipher.NewCBCEncrypter(block, make([]byte, 8)).CryptBlocks(enc, kid)

	out := make([]byte, 16)
	copy(out, unpackBits(enc, 5)[:13])
	out[0] ^= cardType
	out[13] = 1
	for i := 1; i < 14; i++ {
		out[i] ^= out[i-1]
	}
	out[14] = cardType
	out[15] = cardChecksum(out)

	var sb strings.Builder
	for _, b := range out {
		sb.WriteByte(CardAlphabet[b&31])
	}
	return sb.String(), nil
}
