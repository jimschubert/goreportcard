package download

import "testing"

func TestClean(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"github.com/foo/bar", "github.com/foo/bar"},
		{"https://github.com/foo/bar", "github.com/foo/bar"},
		{"https://user@github.com/foo/bar", "github.com/foo/bar"},
		{"github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://user@github.com/foo/bar/v2", "github.com/foo/bar/v2"},
	}

	for _, tt := range cases {
		got := Clean(tt.path)

		if got != tt.want {
			t.Errorf("Clean(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestRepoDir(t *testing.T) {
	tests := []struct {
		path    string
		version string
		want    string
		wantErr bool
	}{
		{"github.com/foo/bar", "v0.1.0", "_repos/src/github.com/foo/bar@v0.1.0", false},
		{"../outside", "v1.0.0", "", true},
		{"github.com/user/module", "../../outside", "", true},
		{"/tmp/outside", "v1.0.0", "", true},
	}

	for _, tc := range tests {
		got, err := RepoDir(tc.path, tc.version)
		if (err != nil) != tc.wantErr {
			t.Errorf("RepoDir(%q, %q) error = %v, wantErr %v", tc.path, tc.version, err, tc.wantErr)
			continue
		}
		if err == nil && got != tc.want {
			t.Errorf("RepoDir(%q, %q) = %q, want %q", tc.path, tc.version, got, tc.want)
		}
	}
}
