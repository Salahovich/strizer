package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// Feed is the signed release metadata published as latest.json.
type Feed struct {
	Version string   `json:"version"`
	URL     string   `json:"url"`
	Size    int64    `json:"size"`
	SHA256  string   `json:"sha256"`
	Notes   []string `json:"notes"`
}

// SignedFeed wraps the exact serialized Feed JSON bytes with its Ed25519 signature.
type SignedFeed struct {
	Payload   json.RawMessage `json:"payload"`
	Signature string          `json:"signature"`
}

// SignFeed serializes feed and signs the exact payload bytes with priv.
func SignFeed(feed Feed, priv ed25519.PrivateKey) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key")
	}
	if err := validateFeed(feed); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(feed)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, payload)
	return json.Marshal(SignedFeed{
		Payload:   payload,
		Signature: base64.StdEncoding.EncodeToString(sig),
	})
}

// VerifyFeed verifies the Ed25519 signature over the exact payload bytes and validates the feed.
func VerifyFeed(raw []byte, pub ed25519.PublicKey) (Feed, error) {
	if len(pub) != ed25519.PublicKeySize {
		return Feed{}, errors.New("update verification key is not configured")
	}
	var env SignedFeed
	if err := json.Unmarshal(raw, &env); err != nil {
		return Feed{}, errors.New("update feed could not be read")
	}
	if len(env.Payload) == 0 || env.Signature == "" {
		return Feed{}, errors.New("update feed is missing its signature")
	}
	sig, err := base64.StdEncoding.DecodeString(env.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Feed{}, errors.New("update feed signature is malformed")
	}
	if !ed25519.Verify(pub, env.Payload, sig) {
		return Feed{}, errors.New("update feed signature verification failed")
	}
	var feed Feed
	if err := json.Unmarshal(env.Payload, &feed); err != nil {
		return Feed{}, errors.New("update feed payload is invalid")
	}
	if err := validateFeed(feed); err != nil {
		return Feed{}, err
	}
	if feed.Notes == nil {
		feed.Notes = []string{}
	}
	return feed, nil
}

func validateFeed(feed Feed) error {
	if _, ok := parseSemver(feed.Version); !ok {
		return errors.New("update feed has an invalid version")
	}
	parsed, err := url.Parse(feed.URL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" {
		return errors.New("update download link must use HTTPS")
	}
	if feed.Size <= 0 {
		return errors.New("update feed has an invalid file size")
	}
	sum, err := hex.DecodeString(feed.SHA256)
	if err != nil || len(sum) != 32 {
		return errors.New("update feed has an invalid SHA-256 digest")
	}
	return nil
}

// CompareSemver returns -1 if a < b, 0 if a == b, and 1 if a > b.
func CompareSemver(a, b string) int {
	va, okA := parseSemver(a)
	vb, okB := parseSemver(b)
	if !okA || !okB {
		return 0
	}
	for i := range 3 {
		if va[i] < vb[i] {
			return -1
		}
		if va[i] > vb[i] {
			return 1
		}
	}
	return 0
}

func parseSemver(s string) ([3]int, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if dash := strings.IndexByte(s, '-'); dash >= 0 {
		s = s[:dash]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// ParseChangelogNotes extracts "- " bullet lines from the matching "## <version>" or "## [<version>]" section.
func ParseChangelogNotes(markdown, version string) []string {
	target := strings.TrimPrefix(strings.TrimSpace(version), "v")
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	inSection := false
	notes := []string{}
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "## ") {
			if inSection {
				break
			}
			heading := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			heading = strings.TrimPrefix(heading, "[")
			if end := strings.IndexAny(heading, "] "); end >= 0 {
				heading = heading[:end]
			}
			if strings.TrimPrefix(heading, "v") == target {
				inSection = true
			}
			continue
		}
		if !inSection {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			item := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			item = strings.ReplaceAll(item, "**", "")
			item = strings.ReplaceAll(item, "`", "")
			if item != "" {
				notes = append(notes, item)
			}
		}
	}
	return notes
}
