package platform

import (
	"crypto/rand"
	"encoding/hex"
)

// RandomHex menghasilkan string heksadesimal acak yang aman secara kriptografis
// sepanjang 2*nBytes karakter.
func RandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
