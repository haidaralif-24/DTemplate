package textfile

import (
	"strings"
	"testing"
)

func TestReadPacketSizeLimit(t *testing.T) {
	const limit = 8 << 20
	packet := strings.Repeat("x", limit)
	if got, err := Read(strings.NewReader(packet)); err != nil || got != packet {
		t.Fatalf("read at limit: %d bytes, error %v", len(got), err)
	}
	if got, err := Read(strings.NewReader(packet + "x")); err == nil || err.Error() != "input exceeds 8 MiB" || got != "" {
		t.Fatalf("read above limit: %d bytes, error %v", len(got), err)
	}
}
