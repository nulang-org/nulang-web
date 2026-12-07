package benchmark

import (
	_ "embed"
	"encoding/json"
	"github.com/nulang-org/nulang-web/adapters/go/examples/hardfind"
)

//go:embed next/fixtures.json
var data []byte

func Fixtures() []hardfind.Listing {
	var rows []hardfind.Listing
	if err := json.Unmarshal(data, &rows); err != nil {
		panic(err)
	}
	return rows
}
