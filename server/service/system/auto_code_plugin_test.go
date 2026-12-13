package system

import (
	"errors"
	"testing"

	"github.com/LightningRAG/LightningRAG/server/model/system/request"
)

func TestInitRejectsInvalidPlugName(t *testing.T) {
	s := new(autoCodePlugin)
	for _, name := range []string{"", ".", "..", "a/b", `a\b`, "a b", `a"b`, "a\nb"} {
		for method, err := range map[string]error{
			"InitMenu":       s.InitMenu(request.InitMenu{PlugName: name}),
			"InitAPI":        s.InitAPI(request.InitApi{PlugName: name}),
			"InitDictionary": s.InitDictionary(request.InitDictionary{PlugName: name}),
		} {
			if !errors.Is(err, errInvalidPlugName) {
				t.Errorf("%s(%q): got %v, want errInvalidPlugName", method, name, err)
			}
		}
	}
	for _, name := range []string{"announcement", "email", "plugin-tool", "my_plugin2"} {
		if !plugNamePattern.MatchString(name) {
			t.Errorf("%q must be accepted", name)
		}
	}
}
