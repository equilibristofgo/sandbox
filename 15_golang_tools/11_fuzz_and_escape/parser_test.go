package fuzzescape

import "testing"

func FuzzParseKeyValue(f *testing.F) {
	f.Add("Host: localhost")
	f.Add("")
	f.Add(":::")
	f.Fuzz(func(t *testing.T, input string) {
		_, _ = ParseKeyValue(input)
	})
}
