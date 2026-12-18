package remote

import "testing"

func TestParseOptsHostAliasWithUnderscore(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  SSHOpts
	}{
		{"test_1", SSHOpts{SSHHost: "test_1"}},
		{"user@dev_box:2222", SSHOpts{SSHUser: "user", SSHHost: "dev_box", SSHPort: "2222"}},
	} {
		got, err := ParseOpts(tc.input)
		if err != nil {
			t.Errorf("ParseOpts(%q): %v", tc.input, err)
			continue
		}
		if *got != tc.want {
			t.Errorf("ParseOpts(%q) = %+v, want %+v", tc.input, *got, tc.want)
		}
	}
}
