package systemctl

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGetUnitsWithoutStatusMarkers(t *testing.T) {
	fakeSystemctl := filepath.Join(t.TempDir(), "systemctl")
	// Model list-units' status marker, which is emitted even without a TTY.
	script := `#!/bin/sh
marker='● '
for arg in "$@"; do
 if [ "$arg" = '--plain' ]; then marker=''; fi
done
printf '%sbroken.service loaded failed failed Broken service\n' "$marker"
printf 'healthy.service loaded active running Healthy service\n'
`
	if err := os.WriteFile(fakeSystemctl, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	original := systemctl
	systemctl = fakeSystemctl
	t.Cleanup(func() { systemctl = original })
	want := []Unit{
		{Name: "broken.service", Load: "loaded", Active: "failed", Sub: "failed", Description: "Broken service"},
		{Name: "healthy.service", Load: "loaded", Active: "active", Sub: "running", Description: "Healthy service"},
	}
	for _, opts := range []Options{{}, {UserMode: true}} {
		got, err := GetUnits(context.Background(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GetUnits(%+v) = %+v, want %+v", opts, got, want)
		}
	}
}
