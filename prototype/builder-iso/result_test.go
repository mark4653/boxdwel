package builder

import (
	"context"
	"errors"
	"testing"
)

func TestSuccess(t *testing.T) {
	if err := Result([]byte("Booting...\r\nBOXDWEL OK\r\n"), nil); err != nil {
		t.Fatal(err)
	}
}

func TestTimeoutAfterSuccessSignal(t *testing.T) {
	err := Result([]byte("BOXDWEL OK\n"), context.DeadlineExceeded)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want timeout, got %v", err)
	}
}

func TestMissingInput(t *testing.T) {
	err := Result([]byte("BOXDWEL MISSING_INPUT\r\n"), nil)
	if !errors.Is(err, ErrMissingInput) {
		t.Fatalf("want missing input, got %v", err)
	}
}

func TestNoUnambiguousResult(t *testing.T) {
	for _, serial := range []string{
		"", "Booting...\n", "log: BOXDWEL OK\n", "BOXDWEL OK",
		"BOXDWEL OK\nBOXDWEL MISSING_INPUT\n",
	} {
		if err := Result([]byte(serial), nil); err == nil || errors.Is(err, ErrMissingInput) {
			t.Errorf("invalid serial output %q returned %v", serial, err)
		}
	}
}
