package nexusmods

import "testing"

func FuzzParseArchiveName(f *testing.F) {
	for _, tc := range archiveNameCases {
		f.Add(tc.in)
	}
	f.Add("")
	f.Fuzz(func(t *testing.T, name string) {
		got, ok := ParseArchiveName(name)
		if !ok {
			return
		}
		if got.Name == "" || got.ModID <= 0 || got.Version == "" || got.Timestamp < 100_000_000 ||
			(got.Ext != "zip" && got.Ext != "7z" && got.Ext != "rar") {
			t.Fatalf("accepted invalid archive name %q: %+v", name, got)
		}
	})
}
