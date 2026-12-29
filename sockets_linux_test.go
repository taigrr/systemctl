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

func TestSocketDiscovery(t *testing.T) {
	tests := []struct {
		name    string
		unit    string
		mode    string
		output  string
		want    []string
		wantErr error
	}{
		{name: "bare service name", unit: "example", mode: "--system", output: "/run/example.sock example.socket example.service\n", want: []string{"example.socket"}},
		{name: "multiple sockets and unrelated services", unit: "example.service", mode: "--user", output: "LISTEN UNIT ACTIVATES\n/run/other.sock other.socket other.service\n/run/one.sock one.socket example.service\n/run/two.sock two.socket example.service\n", want: []string{"one.socket", "two.socket"}},
		{name: "malformed rows and whitespace", unit: "example", mode: "--system", output: "\ninvalid\nmissing columns\n  /run/example.sock\texample.socket\texample.service  \n", want: []string{"example.socket"}},
		{name: "exact service match", unit: "example", mode: "--system", output: "/run/a.sock a.socket other-example.service\n/run/b.sock b.socket example.service.extra\n", want: []string{}},
		{name: "no sockets", unit: "example", mode: "--user", want: []string{}},
		{name: "command failure ignores partial output", unit: "example", mode: "--system", output: "/run/example.sock example.socket example.service\n", want: []string{}, wantErr: ErrBusFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := filepath.Join(t.TempDir(), "systemctl")
			// Validate command flags before emitting fixtures so parsing tests also
			// detect accidental changes to the system/user discovery invocation.
			script := `#!/bin/sh
[ "$#" -eq 5 ] && [ "$1" = list-sockets ] && [ "$2" = "$SOCKET_TEST_MODE" ] && [ "$3" = --all ] && [ "$4" = --no-legend ] && [ "$5" = --no-pager ] || exit 2
printf '%s' "$SOCKET_TEST_OUTPUT"
if [ "$SOCKET_TEST_FAIL" = yes ]; then
 printf '%s\n' 'Failed to connect to bus' >&2
 exit 1
fi
`
			if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			original := systemctl
			systemctl = fake
			t.Cleanup(func() { systemctl = original })
			t.Setenv("SOCKET_TEST_MODE", tt.mode)
			t.Setenv("SOCKET_TEST_OUTPUT", tt.output)
			fail := "no"
			if tt.wantErr != nil {
				fail = "yes"
			}
			t.Setenv("SOCKET_TEST_FAIL", fail)
			got, err := GetSocketsForServiceUnit(context.Background(), tt.unit, Options{UserMode: tt.mode == "--user"})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("sockets = %v, want %v", got, tt.want)
			}
		})
	}
}
