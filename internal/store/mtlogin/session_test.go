package mtlogin

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestSaveReclaimsAbandonedLogins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		save := func(id string, state State) {
			t.Helper()
			if err := s.Save(t.Context(), id, state); err != nil {
				t.Fatal(err)
			}
		}
		save("abandoned", State{})
		save("active", State{})
		time.Sleep(loginTTL / 2)
		active := State{ChannelID: 42}
		save("active", active)
		time.Sleep(loginTTL / 2)
		save("new", State{})

		// Get would remove the expired entry itself.
		if _, ok := s.mem.mtproto["abandoned"]; ok {
			t.Fatal("save retained an expired login")
		}
		if got, err := s.Get(t.Context(), "active"); err != nil || got != active {
			t.Fatalf("refreshed login = %+v, error = %v", got, err)
		}
		time.Sleep(loginTTL / 2)
		if _, err := s.Get(t.Context(), "active"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected refreshed login to expire, got %v", err)
		}
	})
}
