package platform

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 64 << 10

// DecodeJSON membatasi ukuran body (64 KB), menolak field yang tidak dikenal
// (mencegah mass-assignment seperti "role" atau "posko_id"), dan menolak data
// tambahan setelah objek JSON. Bila gagal, respons 400 sudah ditulis dan
// fungsi mengembalikan false.
func DecodeJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		BadRequest(c, "Isi permintaan harus berupa JSON yang valid.")
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		BadRequest(c, "Isi permintaan harus berupa satu objek JSON.")
		return false
	}
	return true
}
