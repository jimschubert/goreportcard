package check

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestGoFiles(t *testing.T) {
	files, skipped, err := GoFiles("testdata/testfiles/")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"testdata/testfiles/a.go", "testdata/testfiles/b.go", "testdata/testfiles/c.go", "testdata/testfiles/d.go"}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("GoFiles(%q) = %v, want %v", "testdata/testfiles/", files, want)
	}

	wantSkipped := []string{"testdata/testfiles/a.pb.go", "testdata/testfiles/a.pb.gw.go"}
	if !reflect.DeepEqual(skipped, wantSkipped) {
		t.Errorf("GoFiles(%q) skipped = %v, want %v", "testdata/testfiles/", skipped, wantSkipped)
	}
}

func TestGoFilesSkipDirs(t *testing.T) {
	cases := []struct {
		name      string
		targetDir string
		file      string
		wantFound bool
	}{
		{name: "root file in dot dir", targetDir: ".", file: "main.go", wantFound: true},
		{name: "subpackage file in dot dir", targetDir: ".", file: "pkg/ok.go", wantFound: true},
		{name: "top-level vendor in dot dir", targetDir: ".", file: "vendor/dep/dep.go", wantFound: false},
		{name: "top-level testdata in dot dir", targetDir: ".", file: "testdata/fixture.go", wantFound: false},
		{name: "top-level third_party in dot dir", targetDir: ".", file: "third_party/ext/ext.go", wantFound: false},
		{name: "top-level Godeps in dot dir", targetDir: ".", file: "Godeps/_workspace/src/dep.go", wantFound: false},
		{name: "nested vendor in dot dir", targetDir: ".", file: "pkg/vendor/nested.go", wantFound: false},
		{name: "target dir itself under testdata", targetDir: "testdata/sub", file: "testdata/sub/ok.go", wantFound: true},
		{name: "vendor inside target dir under testdata", targetDir: "testdata/sub", file: "testdata/sub/vendor/dep.go", wantFound: false},
		{name: "underscore dir in dot dir", targetDir: ".", file: "_scratch/x.go", wantFound: false},
		{name: "hidden dir in dot dir", targetDir: ".", file: ".hidden/x.go", wantFound: false},
		{name: "nested hidden dir", targetDir: ".", file: "pkg/.hidden/x.go", wantFound: false},
		{name: "underscore dir selected as root", targetDir: "_scratch", file: "_scratch/x.go", wantFound: true},
		{name: "hidden dir selected as root", targetDir: ".hidden", file: ".hidden/x.go", wantFound: true},
		{name: "hidden dir inside underscore root", targetDir: "_scratch", file: "_scratch/.cache/x.go", wantFound: false},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			full := filepath.Join(dir, filepath.FromSlash(tt.file))
			if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte("package p\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Chdir(dir)

			target := filepath.FromSlash(tt.targetDir)
			files, _, err := GoFiles(target)
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			if tt.wantFound {
				want = []string{filepath.FromSlash(tt.file)}
			}
			if !reflect.DeepEqual(files, want) {
				t.Errorf("GoFiles(%q) = %v, want %v", target, files, want)
			}
		})
	}
}

func TestGoFilesNestedModuleAndIgnore(t *testing.T) {
	cases := []struct {
		name      string
		goMod     string
		files     []string
		targetDir string
		want      []string
	}{
		{
			name: "nested module skipped",
			goMod: `module example.com/m

go 1.25
`,
			files: []string{"a.go", "sub/go.mod", "sub/b.go", "pkg/c.go"},
			want:  []string{"a.go", "pkg/c.go"},
		},
		{
			name: "nested module selected as root",
			goMod: `module example.com/m

go 1.25
`,
			files:     []string{"sub/go.mod", "sub/b.go"},
			targetDir: "sub",
			want:      []string{"sub/b.go"},
		},
		{
			name: "ignore with ./ matches only module root",
			goMod: `module example.com/m

go 1.25

ignore ./gen
`,
			files: []string{"a.go", "gen/x.go", "pkg/gen/y.go"},
			want:  []string{"a.go", "pkg/gen/y.go"},
		},
		{
			name: "ignore without ./ matches any depth",
			goMod: `module example.com/m

go 1.25

ignore (
	gen
	third/js
)
`,
			files: []string{"a.go", "gen/x.go", "pkg/gen/y.go", "pkg/third/js/z.go", "pkg/third/ok.go"},
			want:  []string{"a.go", "pkg/third/ok.go"},
		},
		{
			name: "subdirectory root honors parent module ./ ignore",
			goMod: `module example.com/m

go 1.25

ignore ./pkg/gen
`,
			files:     []string{"pkg/a.go", "pkg/gen/x.go", "pkg/sub/gen/y.go"},
			targetDir: "pkg",
			want:      []string{"pkg/a.go", "pkg/sub/gen/y.go"},
		},
		{
			name: "subdirectory root honors parent module any-depth ignore",
			goMod: `module example.com/m

go 1.25

ignore gen
`,
			files:     []string{"pkg/a.go", "pkg/gen/x.go", "pkg/sub/gen/y.go"},
			targetDir: "pkg",
			want:      []string{"pkg/a.go"},
		},
		{
			name: "ignored dir selected as root",
			goMod: `module example.com/m

go 1.25

ignore ./gen
`,
			files:     []string{"gen/x.go"},
			targetDir: "gen",
			want:      []string{"gen/x.go"},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, content string) {
				full := filepath.Join(dir, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write("go.mod", tt.goMod)
			for _, f := range tt.files {
				content := "package p\n"
				if strings.HasSuffix(f, "go.mod") {
					content = "module example.com/sub\n\ngo 1.25\n"
				}
				write(f, content)
			}
			t.Chdir(dir)

			target := tt.targetDir
			if target == "" {
				target = "."
			}
			files, _, err := GoFiles(filepath.FromSlash(target))
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, w := range tt.want {
				want = append(want, filepath.FromSlash(w))
			}
			sort.Strings(files)
			if !reflect.DeepEqual(files, want) {
				t.Errorf("GoFiles(%q) = %v, want %v", target, files, want)
			}
		})
	}
}

func TestMakeFilename(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"/github.com/foo/bar/baz.go", "bar/baz.go"},
	}

	for _, tt := range cases {
		if got := makeFilename(tt.fn); got != tt.want {
			t.Errorf("makeFilename(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}

func TestFileURL(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"/github.com/foo/testrepo@v0.1.0/bar/baz.go", "https://github.com/foo/testrepo/blob/v0.1.0/bar/baz.go"},
		{"/github.com/foo/testrepo@v0.0.0-20211126063219-a5e10ccf946a/bar/baz.go", "https://github.com/foo/testrepo/blob/a5e10ccf946a/bar/baz.go"},
		{"/github.com/foo/testrepo@v20.10.11+incompatible/bar/baz.go", "https://github.com/foo/testrepo/blob/v20.10.11/bar/baz.go"},
		{"/github.com/foo/testrepo@v0.1.0-alpha/bar/baz.go", "https://github.com/foo/testrepo/blob/v0.1.0-alpha/bar/baz.go"},
	}

	for _, tt := range cases {
		if got := fileURL(tt.fn); got != tt.want {
			t.Errorf("fileURL(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}

}

func TestDisplayFilename(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"foo@v0.1.0/bar/baz.go", "bar/baz.go"},
		{"foo@v0.1.0/a/b/c/d/baz.go", "a/b/c/d/baz.go"},
	}

	for _, tt := range cases {
		if got := displayFilename(tt.fn); got != tt.want {
			t.Errorf("displayFilename(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}
