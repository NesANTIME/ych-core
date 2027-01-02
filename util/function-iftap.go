package util

import (
	"crypto/sha256"
	"fmt"
	"regexp"
)

// function/iftap.go
func SanitizeLabName(name string, prefix string) string {
	invalidChars := regexp.MustCompile(`[^A-Za-z0-9_-]`)
	clean := invalidChars.ReplaceAllString(name, "")

	if clean == name && clean != "" && len(clean) <= (15-len(prefix)) {
		return clean
	}

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(name)))[:6]
	if len(clean) > 4 {
		clean = clean[:4]
	}
	return clean + "-" + hash
}
