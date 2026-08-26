package vault

import (
	"encoding/base64"
	"fmt"
)

const encPrefix = "cfgkit:"

// Encrypt encodes a plaintext secret (demo obfuscation).
func Encrypt(plain string) (string, error) {
	if plain == "" {
		return "", fmt.Errorf("vault: empty secret")
	}
	return encPrefix + base64.StdEncoding.EncodeToString([]byte(plain)), nil
}

// Decrypt decodes an encrypted secret.
func Decrypt(enc string) (string, error) {
	if !hasPrefix(enc, encPrefix) {
		return "", fmt.Errorf("vault: corrupt encoding")
	}
	raw, err := base64.StdEncoding.DecodeString(enc[len(encPrefix):])
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func hasPrefix(s, p string) bool {
	return len(s) >= len(p) && s[:len(p)] == p
}
