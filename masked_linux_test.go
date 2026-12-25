//go:build linux

package systemctl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMaskedUnitQueries(t *testing.T) {
	tests := []struct {
		name   string
		unit   string
		opts   Options
		output string
		want   bool
	}{
		{name: "bare name", unit: "backup", output: "backup.service masked enabled\n", want: true},
		{name: "suffixed user unit", unit: "backup.timer", opts: Options{UserMode: true}, output: "backup.timer masked enabled\n", want: true},
		{name: "dotted instance name", unit: "backup.daily@home.service", output: "backup.daily@home.service masked -\n", want: true},
		{name: "exact match only", unit: "backup", output: "backup.daily.service masked enabled\n"},
		{name: "disabled is not masked", unit: "backup", output: "backup.service disabled enabled\n"},
		{name: "empty listing", unit: "backup"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			outputPath := filepath.Join(directory, "output")
			argsPath := filepath.Join(directory, "args")
			binaryPath := filepath.Join(directory, "systemctl")
			if err := os.WriteFile(outputPath, []byte(test.output), 0o600); err != nil {
				t.Fatal(err)
			}
			script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + argsPath + "'\ncat '" + outputPath + "'\n"
			if err := os.WriteFile(binaryPath, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			original := systemctl
			systemctl = binaryPath
			t.Cleanup(func() { systemctl = original })
			got, err := IsMasked(context.Background(), test.unit, test.opts)
			if err != nil || got != test.want {
				t.Fatalf("IsMasked() = %v, %v; want %v, nil", got, err, test.want)
			}
			mode := "--system"
			if test.opts.UserMode {
				mode = "--user"
			}
			wantArgs := "list-unit-files\n" + mode + "\n--state=masked\n"
			gotArgs, err := os.ReadFile(argsPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotArgs) != wantArgs {
				t.Fatalf("arguments = %q, want %q", gotArgs, wantArgs)
			}
		})
	}
}

func TestMaskedUnitQueriesRejectFailedListing(t *testing.T) {
	binaryPath := filepath.Join(t.TempDir(), "systemctl")
	// Even plausible stdout must not be accepted when the command fails.
	script := "#!/bin/sh\nprintf 'backup.service masked enabled\\n'\nprintf 'Failed to connect to bus\\n' >&2\nexit 1\n"
	if err := os.WriteFile(binaryPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	original := systemctl
	systemctl = binaryPath
	t.Cleanup(func() { systemctl = original })
	units, err := GetMaskedUnits(context.Background(), Options{})
	if !errors.Is(err, ErrBusFailure) || !reflect.DeepEqual(units, []string{}) {
		t.Fatalf("GetMaskedUnits() = %v, %v; want empty list and ErrBusFailure", units, err)
	}
	masked, err := IsMasked(context.Background(), "backup", Options{})
	if masked || !errors.Is(err, ErrBusFailure) {
		t.Fatalf("IsMasked() = %v, %v; want false and ErrBusFailure", masked, err)
	}
}
