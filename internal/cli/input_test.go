package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReadCommandPacketSizeLimit(t *testing.T) {
	const limit = 8 << 20
	for _, mode := range []string{"exact", "excess", "failure"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPacketProducer$", "--", mode)
			got, err := readCommand(cmd)
			if ctx.Err() != nil {
				t.Fatal("reader waited for the producer to finish")
			}
			if cmd.ProcessState == nil {
				t.Fatal("reader did not wait for the producer")
			}
			switch mode {
			case "exact":
				if err != nil || got != strings.Repeat("x", limit) {
					t.Fatalf("read at limit: %d bytes, error %v", len(got), err)
				}
			case "excess":
				if err == nil || err.Error() != "input exceeds 8 MiB" || got != "" {
					t.Fatalf("read above limit: %d bytes, error %v", len(got), err)
				}
			case "failure":
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 || got != "" {
					t.Fatalf("read from failed producer: %d bytes, error %v", len(got), err)
				}
			}
		})
	}
}

func TestPacketProducer(t *testing.T) {
	if !slices.Contains(os.Args, "--") {
		return
	}
	mode := os.Args[len(os.Args)-1]
	if mode == "failure" {
		_, _ = os.Stdout.WriteString("packet")
		os.Exit(7)
	}
	chunk := strings.Repeat("x", 32<<10)
	for i := 0; mode == "excess" || i < 256; i++ {
		if _, err := os.Stdout.WriteString(chunk); err != nil {
			os.Exit(3)
		}
		if mode == "excess" {
			// Keep producing beyond the limit without accumulating a large fixture.
			time.Sleep(time.Millisecond)
		}
	}
	os.Exit(0)
}
