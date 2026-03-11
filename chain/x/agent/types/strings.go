package types

import "strconv"

func Uint64ToString(v uint64) string {
	return strconv.FormatUint(v, 10)
}
