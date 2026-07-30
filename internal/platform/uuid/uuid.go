package uuid

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

type UUID string

const Nil UUID = ""

func New() UUID {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		panic(fmt.Errorf("generate UUID: %w", err))
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := make([]byte, 36)
	hex.Encode(encoded[0:8], bytes[0:4])
	encoded[8] = '-'
	hex.Encode(encoded[9:13], bytes[4:6])
	encoded[13] = '-'
	hex.Encode(encoded[14:18], bytes[6:8])
	encoded[18] = '-'
	hex.Encode(encoded[19:23], bytes[8:10])
	encoded[23] = '-'
	hex.Encode(encoded[24:36], bytes[10:16])
	return UUID(encoded)
}

func Parse(value string) (UUID, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return Nil, errors.New("invalid UUID")
	}
	raw := strings.ReplaceAll(value, "-", "")
	if len(raw) != 32 {
		return Nil, errors.New("invalid UUID")
	}
	if _, err := hex.DecodeString(raw); err != nil {
		return Nil, errors.New("invalid UUID")
	}
	return UUID(value), nil
}

func (u UUID) String() string { return string(u) }

func (u UUID) Value() (driver.Value, error) {
	if u == Nil {
		return nil, nil
	}
	return string(u), nil
}

func (u *UUID) Scan(src any) error {
	if src == nil {
		*u = Nil
		return nil
	}
	var value string
	switch typed := src.(type) {
	case string:
		value = typed
	case []byte:
		value = string(typed)
	default:
		return fmt.Errorf("scan UUID from %T", src)
	}
	parsed, err := Parse(value)
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}
