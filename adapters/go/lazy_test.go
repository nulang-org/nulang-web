package web

import (
	"net/http/httptest"
	"testing"
)

func TestIsFragment(t *testing.T) {
	for _, tc := range []struct {
		hx, restore string
		want        bool
	}{{"true", "", true}, {"true", "true", false}, {"", "", false}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("HX-Request", tc.hx)
		r.Header.Set("HX-History-Restore-Request", tc.restore)
		if IsFragment(r) != tc.want {
			t.Fatal(tc)
		}
	}
}
