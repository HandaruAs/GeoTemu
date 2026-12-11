package platform

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

const (
	visitorTTL    = 10 * time.Minute
	sweepInterval = time.Minute
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipLimiter struct {
	mu        sync.Mutex
	visitors  map[string]*visitor
	limit     rate.Limit
	burst     int
	lastSweep time.Time
}

func (l *ipLimiter) get(ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	// bersihkan IP yang lama tidak muncul, supaya map tidak membengkak
	if now.Sub(l.lastSweep) > sweepInterval {
		for k, v := range l.visitors {
			if now.Sub(v.lastSeen) > visitorTTL {
				delete(l.visitors, k)
			}
		}
		l.lastSweep = now
	}

	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.visitors[ip] = v
	}
	v.lastSeen = now
	return v.limiter
}

// PerMinute mengubah "n permintaan per menit" menjadi rate.Limit.
func PerMinute(n int) rate.Limit {
	return rate.Every(time.Minute / time.Duration(n))
}

// RateLimit membatasi permintaan per alamat IP (token bucket). Tiap pemanggilan
// RateLimit punya penampung sendiri, jadi limiter untuk login bisa dibuat lebih
// ketat daripada limiter umum.
func RateLimit(limit rate.Limit, burst int) gin.HandlerFunc {
	l := &ipLimiter{visitors: make(map[string]*visitor), limit: limit, burst: burst, lastSweep: time.Now()}
	return func(c *gin.Context) {
		res := l.get(c.ClientIP()).Reserve()
		if !res.OK() {
			c.Header("Retry-After", "60")
			Fail(c, http.StatusTooManyRequests, "rate_limited", "Terlalu banyak permintaan. Coba lagi sebentar.")
			return
		}
		if delay := res.Delay(); delay > 0 {
			res.Cancel()
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(delay.Seconds()))))
			Fail(c, http.StatusTooManyRequests, "rate_limited", "Terlalu banyak permintaan. Coba lagi sebentar.")
			return
		}
		c.Next()
	}
}
