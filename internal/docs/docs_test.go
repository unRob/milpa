package docs_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/unrob/milpa/internal/docs"
)

func TestFromQuery(t *testing.T) {
	mockFS := fstest.MapFS{
		"docs/empty/dir": &fstest.MapFile{
			Mode: fs.ModeDir | 0755,
		},
		"docs/extensionless/file": &fstest.MapFile{
			Data: []byte("empty"),
		},
		"docs/exact/file.md": &fstest.MapFile{
			Data: []byte("exact match"),
		},
		"docs/group/index.md": &fstest.MapFile{
			Data: []byte("index file"),
		},
	}

	docs.OpenDir = func(path string) (fs.FS, error) {
		return mockFS, nil
	}

	cases := []struct {
		Path     []string
		Errors   string
		Contents string
	}{
		{
			Path:   []string{"empty", "dir"},
			Errors: "Missing topic named <docs/empty/dir.md>",
		},
		{
			Path:   []string{"extensionless", "file"},
			Errors: "Missing topic named <docs/extensionless/file.md>",
		},
		{
			Path:     []string{"exact", "file"},
			Contents: "exact match",
		},
		{
			Path:     []string{"group"},
			Contents: "index file",
		},
	}

	for _, c := range cases {
		t.Run(strings.Join(c.Path, " "), func(t *testing.T) {
			got, err := docs.FromQuery(c.Path)
			if c.Errors != "" && err != nil {
				if !strings.Contains(err.Error(), c.Errors) {
					t.Fatalf("Failed with unexpected error. Wanted: %s, got: %v", c.Errors, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error %v", err)
			}

			if c.Contents != "" && !strings.Contains(string(got), c.Contents) {
				t.Fatalf("Failed with unexpected contents. Wanted: %q, got: %q", c.Contents, string(got))
			}
		})
	}
}
