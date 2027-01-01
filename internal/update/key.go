// Package update verifies signed release feeds, downloads the Windows installer,
// verifies its SHA-256 digest, and launches silent updates.
package update

import (
	"crypto/ed25519"
	"encoding/base64"
)

// FeedURL is the fixed HTTPS location of Strizer's signed release feed.
const FeedURL = "https://github.com/Salahovich/strizer/releases/latest/download/latest.json"

// PublicKeyBase64 is the embedded Ed25519 public key used to verify latest.json.
// The matching private key is kept only in GitHub Actions secret STRIZER_UPDATE_KEY.
var PublicKeyBase64 = "ylIlBm4BKUTittG/5jYMtc/WLBaDO37pEarpKAS4KTY="

// PublicKey decodes PublicKeyBase64 into an Ed25519 public key, or nil if unset/invalid.
func PublicKey() ed25519.PublicKey {
	if PublicKeyBase64 == "" {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(PublicKeyBase64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil
	}
	return ed25519.PublicKey(raw)
}
