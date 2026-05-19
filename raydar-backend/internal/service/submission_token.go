package service

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Submission token format: RDR-XXXX-XXXX-XXXX (RFC 4648 base32, 60 bits).
// Combined with the per-user lookup in FindActiveByToken, brute force is not
// a meaningful threat.
const (
	submissionTokenBytes = 8 // 64 random bits; first 12 base32 chars (60 bits) used

	// SubmissionTokenPrefix is the displayed-form prefix; ingestion uses it
	// to build a Gmail subject filter so forwarded emails are discoverable.
	SubmissionTokenPrefix = "RDR-"

	SubmissionTokenLifetime = 24 * time.Hour
)

var submissionTokenEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Matches displayed form, tolerating Fwd:/brackets/case variants.
var submissionTokenPattern = regexp.MustCompile(`(?i)RDR-([A-Z2-7]{4})-([A-Z2-7]{4})-([A-Z2-7]{4})`)

func GenerateSubmissionToken() (string, error) {
	var b [submissionTokenBytes]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("submission token rng: %w", err)
	}
	raw := submissionTokenEncoding.EncodeToString(b[:])
	return SubmissionTokenPrefix + raw[:4] + "-" + raw[4:8] + "-" + raw[8:12], nil
}

// ExtractSubmissionToken returns the first token in subject (canonical
// uppercase form), or "" when none is present.
func ExtractSubmissionToken(subject string) string {
	m := submissionTokenPattern.FindStringSubmatch(subject)
	if len(m) < 4 {
		return ""
	}
	return strings.ToUpper(SubmissionTokenPrefix + m[1] + "-" + m[2] + "-" + m[3])
}
