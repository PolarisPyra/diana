package store

import (
	"context"
	"crypto/rand"
	"math/big"

	"golang.org/x/crypto/bcrypt"
)

// CreateOwner is core/data/database.py Data.create_owner: a "sysowner" user
// with permission 255, a random 20 character password and a card with the
// given access code (Python default "00000000000000000000"). email nil is NULL.
func (d *Data) CreateOwner(ctx context.Context, email *string, code string) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	pw := make([]byte, 20)
	for i := range pw {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			d.Log.Errorf("Failed to create owner with email %s", pyOptS(email))
			return
		}
		pw[i] = alphabet[n.Int64()]
	}
	hash, err := bcrypt.GenerateFromPassword(pw, bcrypt.DefaultCost)
	if err != nil {
		d.Log.Errorf("Failed to create owner with email %s", pyOptS(email))
		return
	}
	username, hs := "sysowner", string(hash)
	userID, ok := d.User.CreateUser(ctx, nil, &username, email, &hs, 255)
	if !ok {
		d.Log.Errorf("Failed to create owner with email %s", pyOptS(email))
		return
	}
	if _, ok := d.Card.CreateCard(ctx, userID, code); !ok {
		d.Log.Errorf("Failed to create card for owner with id %d", userID)
		return
	}
	d.Log.Warnf("Successfully created owner with email %s, access code %s, and password %s Make sure to change this password and assign a real card ASAP!", pyOptS(email), code, string(pw))
}
