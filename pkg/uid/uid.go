package uid

import (
	"errors"
	"strings"
	"time"

	"github.com/segmentio/ksuid"
)

type ID = ksuid.KSUID

func New() ID {
	return ksuid.New()
}

func AddPrefix(id ID, prefix string) string {
	return prefix + "_" + id.String()
}

func NewPrefix(prefix string) string {
	return prefix + "_" + ksuid.New().String()
}

func FromPrefix(prefix string, id string) (ID, error) {
	s, ok := strings.CutPrefix(id, prefix+"_")
	if !ok {
		return ID{}, errors.New("prefix did not match id")
	}
	return FromBytes([]byte(s))
}

func FromString(s string) (ID, error) {
	return FromBytes([]byte(s))
}

func FromBytes(b []byte) (ID, error) {
	id, err := ksuid.FromBytes(b)
	return id, err
}

func GetTime(id ID) (time.Time, error) {
	if id.IsNil() {
		panic("id can not be nil")
	}
	return id.Time(), nil
}

// Compare returns an int representing the comparison.
//
//	0=qeual -1=a<b +1=a>b
func Compare(a ID, b ID) int {
	return ksuid.Compare(a, b)
}
