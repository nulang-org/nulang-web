package web

import (
	"strings"
	"testing"
)

func TestComponentLayout(t *testing.T) {
	type data struct{ Name string }
	c, err := ParseComponent[data]("item", "<p>{{.Name}}</p>")
	if err != nil {
		t.Fatal(err)
	}
	l, err := ParseComponent[LayoutData]("layout", "<main>{{.Body}}</main>")
	if err != nil {
		t.Fatal(err)
	}
	out, err := Compose(l, c, data{"<script>alert(1)</script>"})
	if err != nil || string(out) != "<main><p>&lt;script&gt;alert(1)&lt;/script&gt;</p></main>" {
		t.Fatalf("%s %v", out, err)
	}
}
func TestComponentURLContext(t *testing.T) {
	c, err := ParseComponent[string]("link", "<a href=\"{{.}}\">link</a>")
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.HTML("javascript:alert(1)")
	if err != nil || !strings.Contains(string(out), "#ZgotmplZ") {
		t.Fatalf("%s %v", out, err)
	}
}
