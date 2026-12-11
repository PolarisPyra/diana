package eaapi

import (
	"crypto/md5"
	"crypto/rc4"
	"encoding/hex"
	"fmt"
	"regexp"
)

var infoRe = regexp.MustCompile(`^(\d)-([0-9a-f]{8})-([0-9a-f]{4})$`)

// Crypt en/decrypts a packet for an x-eamuse-info header value. RC4 is
// symmetric, so the same call does both.
func Crypt(data []byte, info string, secret []byte) ([]byte, error) {
	m := infoRe.FindStringSubmatch(info)
	if m == nil {
		return nil, fmt.Errorf("eaapi: invalid eamuse info key %q", info)
	}
	if m[1] != "1" {
		return nil, fmt.Errorf("eaapi: unsupported encryption version %s", m[1])
	}
	secs, _ := hex.DecodeString(m[2])
	rng, _ := hex.DecodeString(m[3])
	key := md5.Sum(append(append(secs, rng...), secret...))
	c, err := rc4.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	c.XORKeyStream(out, data)
	return out, nil
}
