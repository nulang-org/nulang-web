package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPilot(t *testing.T) {
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, httptest.NewRequest("GET", "/search?q=thinkpad", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "ThinkPad") {
		t.Fatal(w.Code, w.Body.String())
	}
}
