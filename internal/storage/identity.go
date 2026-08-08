package storage

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"time"
)

// crockfordEncoding is a lowercase Crockford base32 alphabet. Crockford's
// alphabet preserves byte-order when encoding fixed-width input, which is
// what makes the generated IDs lexicographically sortable.
var crockfordEncoding = base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding)

// NewID generates a stable, sortable, opaque identifier prefixed with the
// given entity name (e.g. "evt", "task", "sess", "repo"). It is not a
// third-party ULID implementation; it is a small stdlib-only equivalent:
// the first 6 bytes encode the current UTC time in milliseconds (giving
// millisecond-resolution, monotonically-sortable ordering across IDs
// generated in different milliseconds) and the remaining 10 bytes are
// cryptographically random (giving practical global uniqueness for IDs
// generated within the same millisecond).
//
// The result is safe to use as a SQLite TEXT primary key and is never
// reused.
func NewID(prefix string) string {
	var buf [16]byte

	ms := time.Now().UTC().UnixMilli()
	buf[0] = byte(ms >> 40)
	buf[1] = byte(ms >> 32)
	buf[2] = byte(ms >> 24)
	buf[3] = byte(ms >> 16)
	buf[4] = byte(ms >> 8)
	buf[5] = byte(ms)

	if _, err := rand.Read(buf[6:]); err != nil {
		// crypto/rand.Read only fails if the OS entropy source is
		// unavailable, which is an unrecoverable environment failure. Panic
		// rather than silently degrading ID uniqueness guarantees.
		panic(fmt.Sprintf("storage: failed to read random bytes for ID generation: %v", err))
	}

	return prefix + "_" + crockfordEncoding.EncodeToString(buf[:])
}
