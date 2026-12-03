package plugin

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A check-in that finds its account's sign-in expired marks the account,
// as a fetch or a models hook saying so does (#8626: a Qoder CN check-in
// whose refresh the vendor refused answered signIn "expired", the host
// dropped it, and the card kept showing a live sign-in). It does so
// whether the hook answers it or throws it; a check-in that says nothing
// of the sign-in marks nothing.
func TestPluginCheckinSaysItsSignInExpired(t *testing.T) {
	sandbox(t)
	t.Setenv("FAKE_CHECKIN", filepath.Join(t.TempDir(), "presses"))
	said := make(chan string, 16)
	OnSignIn(func(provider, account, s string) { said <- provider + " " + account + " " + s })
	t.Cleanup(func() { OnSignIn(nil) })
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	abs, _ := filepath.Abs("testdata/fake/index.js")
	if _, err := Add(ctx, abs); err != nil {
		t.Fatal(err)
	}
	if _, err := Providers(ctx); err != nil {
		t.Fatal(err)
	}
	account := func(key string) string {
		t.Helper()
		s, err := APIKey(ctx, "fakeco", 0, nil, key, NewAccount)
		if err != nil {
			t.Fatal(err)
		}
		return s.Account
	}
	expired, gone, claim := account("ck-expired"), account("ck-gone"), account("ck-claim")

	c, err := AccountCheckin(ctx, "fakeco", expired)
	if err != nil || c.Outcome != "failed" || c.Message != "FakeCo sign-in has expired" {
		t.Fatalf("ck-expired: %+v, %v", c, err)
	}
	if _, err := AccountCheckin(ctx, "fakeco", gone); err == nil || !strings.Contains(err.Error(), "FakeCo refused the refresh") {
		t.Fatalf("ck-gone: %v", err)
	}
	if c, err := AccountCheckin(ctx, "fakeco", claim); err != nil || c.Outcome != "claimed" {
		t.Fatalf("ck-claim: %+v, %v", c, err)
	}
	Told()
	var got []string
	for len(said) > 0 {
		got = append(got, <-said)
	}
	want := []string{"fakeco " + expired + " expired", "fakeco " + gone + " expired"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("told of the sign-ins:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
