package check

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPercentage(t *testing.T) {
	g := License{"testdata/testfiles", []string{}}
	p, _, err := g.Percentage()
	if err != nil {
		t.Fatal(err)
	}
	if p != 1.0 {
		t.Errorf("License check failed")
	}
}

func TestLicensePercentage(t *testing.T) {
	for _, tt := range []struct {
		name     string
		filename string
		want     float64
	}{
		{name: "license file", filename: "LICENSE.txt", want: 1},
		{name: "license Go source", filename: "license.go", want: 0},
		{name: "uppercase Go extension", filename: "LICENSE.GO", want: 0},
		{name: "no license", filename: "main.go", want: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, tt.filename), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			score, summaries, err := (License{Dir: dir}).Percentage()
			if err != nil {
				t.Fatal(err)
			}
			if score != tt.want {
				t.Fatalf("score = %v, want %v", score, tt.want)
			}
			if tt.want == 0 && (len(summaries) != 1 || summaries[0].Filename != "No license file found" || summaries[0].FileURL != "http://choosealicense.com/") {
				t.Fatalf("missing license summary = %#v", summaries)
			}
			if tt.want == 1 && len(summaries) != 0 {
				t.Fatalf("unexpected license summaries: %#v", summaries)
			}
		})
	}
}
