package bot

import "testing"

func TestIsPhone(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"+959789456123", true},
		{"959789456123", true},
		{"+1234567", true},
		{"+123456789012345", true},
		{"+123456", false},
		{"+1234567890123456", false},
		{"+95978945612a", false},
		{"+95 9789456123", false},
		{"", false},
		{"abc", false},
	}
	for _, c := range cases {
		if got := isPhone(c.s); got != c.want {
			t.Errorf("isPhone(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsCode(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"1234", true},
		{"12345", true},
		{"1234567", true},
		{"123", false},
		{"12345678", false},
		{"1234a", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isCode(c.s); got != c.want {
			t.Errorf("isCode(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"123456", true},
		{"0", true},
		{"", false},
		{"12a34", false},
		{"-123", false},
		{" 123", false},
	}
	for _, c := range cases {
		if got := isNumeric(c.s); got != c.want {
			t.Errorf("isNumeric(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestQuotaStr(t *testing.T) {
	cases := []struct {
		v    int
		want string
	}{
		{-1, "∞"},
		{0, "0"},
		{20, "20"},
		{9999, "9999"},
	}
	for _, c := range cases {
		if got := quotaStr(c.v); got != c.want {
			t.Errorf("quotaStr(%d) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestRoleEmoji(t *testing.T) {
	cases := []struct {
		role string
		want string
	}{
		{"superadmin", "👑"},
		{"admin", "🛡️"},
		{"user", "👤"},
		{"", "👤"},
		{"unknown", "👤"},
	}
	for _, c := range cases {
		if got := roleEmoji(c.role); got != c.want {
			t.Errorf("roleEmoji(%q) = %q, want %q", c.role, got, c.want)
		}
	}
}

func TestMaskPhone(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"959687094963", "9596•••963"},
		{"123456", "123456"},
		{"1234567", "1234•••567"},
		{"", ""},
		{"abc", "abc"},
	}
	for _, c := range cases {
		if got := maskPhone(c.in); got != c.want {
			t.Errorf("maskPhone(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
