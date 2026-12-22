package textfile

import (
	"fmt"
	"io"
)

func Read(r io.Reader) (string, error) {
	const limit = 8 << 20
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if len(b) > limit {
		return "", fmt.Errorf("input exceeds 8 MiB")
	}
	return string(b), e
}
