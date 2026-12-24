package builder

import (
	"errors"
	"strings"
)

var ErrMissingInput = errors.New("missing input file")

// Result checks the builder's serial output after the VM exits.
func Result(serial []byte, runErr error) error {
	if runErr != nil {
		return runErr
	}
	var result string
	lines := strings.ReplaceAll(string(serial), "\r\n", "\n")
	for _, line := range strings.SplitAfter(lines, "\n") {
		if strings.HasPrefix(line, "BOXDWEL ") {
			if result != "" {
				return errors.New("multiple builder results")
			}
			result = line
		}
	}
	switch result {
	case "BOXDWEL OK\n":
		return nil
	case "BOXDWEL ACCOUNT_EXISTS\n":
		return errors.New("guest account or group already exists, choose another --user")
	case "BOXDWEL RUNTIME_CONFLICT\n":
		return errors.New("guest already provides conflicting startup or sudo files")
	case "BOXDWEL UNSAFE_DISK\n":
		return errors.New("builder refused an unrecognized or non-empty disk")
	case "BOXDWEL INVALID_ARCHIVE\n":
		return errors.New("rootfs extraction rejected or incomplete")
	case "BOXDWEL MISSING_INPUT\n":
		return ErrMissingInput
	default:
		return errors.New("no valid builder result")
	}
}
