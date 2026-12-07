package web

import (
	"bytes"
	"html/template"
)

// Component renders typed data using trusted application-owned template source.
// Never parse user-supplied templates or pass untrusted template.HTML values.
type Component[T any] struct{ tmpl *template.Template }

func ParseComponent[T any](name, source string) (Component[T], error) {
	t, err := template.New(name).Option("missingkey=error").Parse(source)
	return Component[T]{tmpl: t}, err
}

// HTML buffers execution so failed templates cannot emit partial output.
func (c Component[T]) HTML(data T) (template.HTML, error) {
	var b bytes.Buffer
	if err := c.tmpl.Execute(&b, data); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

type LayoutData struct{ Body template.HTML }

// Compose inserts rendered markup into a trusted layout's HTML body context.
func Compose[T any](layout Component[LayoutData], child Component[T], data T) (template.HTML, error) {
	body, err := child.HTML(data)
	if err != nil {
		return "", err
	}
	return layout.HTML(LayoutData{Body: body})
}
