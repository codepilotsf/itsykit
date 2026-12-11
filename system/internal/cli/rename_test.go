package cli

import (
	"bytes"
	"context"
	"testing"

	"itsy/internal/buildinfo"
)

func TestCanonicalAndReleasedUpdaterVersionProbes(t *testing.T) {
	for _, tc := range []struct{ executable, want string }{
		{"/tmp/itsy", "ItsyKit "},
		{"/tmp/.itsy-update-123", "ItsyWeb "},
		{"/tmp/.itsykit-update-123", "ItsyKit "},
	} {
		var out, errOut bytes.Buffer
		if code := RunExecutable(context.Background(), tc.executable, []string{"version"}, &out, &errOut); code != 0 || out.String() != tc.want+buildinfo.Version+"\n" || errOut.Len() != 0 {
			t.Fatalf("%s: code=%d out=%q err=%q", tc.executable, code, out.String(), errOut.String())
		}
	}
}
