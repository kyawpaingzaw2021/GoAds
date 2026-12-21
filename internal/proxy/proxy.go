package proxy

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// Allowed protocols — Node.js ALLOWED ရဲ့ 1:1
var Allowed = []string{"socks5h", "socks5", "socks4"}

const DefaultLatency = 99999

// Sanitize — Node.js sanitizeProxy() ရဲ့ 1:1 equivalent
// HTTP/HTTPS → reject
// No protocol → auto-format based on separators
// Non-socks → reject
// Invalid port → reject
func Sanitize(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || strings.HasPrefix(p, "#") {
		return ""
	}

	lower := strings.ToLower(p)

	// Reject HTTP/HTTPS (Telegram SOCKS5 only)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return ""
	}

	// No protocol → auto-format
	if !strings.Contains(p, "://") {
		// CSV format: ip,port,user,pass
		if strings.Contains(p, ",") {
			parts := strings.Split(p, ",")
			if len(parts) >= 4 {
				return fmt.Sprintf("socks5://%s:%s@%s:%s",
					strings.TrimSpace(parts[2]),
					strings.TrimSpace(parts[3]),
					strings.TrimSpace(parts[0]),
					strings.TrimSpace(parts[1]),
				)
			}
			if len(parts) == 2 {
				return fmt.Sprintf("socks5://%s:%s",
					strings.TrimSpace(parts[0]),
					strings.TrimSpace(parts[1]),
				)
			}
			return ""
		}
		// Colon format: ip:port:user:pass
		parts := strings.Split(p, ":")
		if len(parts) == 4 {
			return fmt.Sprintf("socks5://%s:%s@%s:%s",
				strings.TrimSpace(parts[2]),
				strings.TrimSpace(parts[3]),
				strings.TrimSpace(parts[0]),
				strings.TrimSpace(parts[1]),
			)
		}
		// Plain ip:port → add socks5://
		p = "socks5://" + p
	}

	// Parse URL
	u, err := url.Parse(p)
	if err != nil {
		return ""
	}

	proto := strings.TrimSuffix(u.Scheme, ":")
	allowed := false
	for _, a := range Allowed {
		if proto == a {
			allowed = true
			break
		}
	}
	if !allowed {
		return ""
	}

	port := u.Port()
	if port == "" {
		return ""
	}
	var portNum int
	if _, err := fmt.Sscanf(port, "%d", &portNum); err != nil || portNum < 1 || portNum > 65535 {
		return ""
	}

	host := u.Hostname()
	if host == "" {
		return ""
	}

	// Reconstruct with auth (URL-encoded)
	auth := ""
	if u.User != nil {
		user := u.User.Username()
		pass, _ := u.User.Password()
		if user != "" || pass != "" {
			auth = fmt.Sprintf("%s:%s@", url.QueryEscape(user), url.QueryEscape(pass))
		}
	}

	return fmt.Sprintf("%s://%s%s:%s", proto, auth, host, port)
}

// LoadProxies — file ကနေ sanitized proxies ဖတ်
func LoadProxies(file string) []string {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if s := Sanitize(line); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// SaveProxies — proxies ကို file ထဲ သိမ်း
func SaveProxies(file string, list []string) error {
	content := strings.Join(list, "\n") + "\n"
	return os.WriteFile(file, []byte(content), 0o644)
}

// PoolStats — total + per-protocol counts
type PoolStats struct {
	Total int
	Types map[string]int
}

func Stats(list []string) PoolStats {
	s := PoolStats{Total: len(list), Types: map[string]int{}}
	for _, p := range list {
		t := strings.SplitN(p, "://", 2)[0]
		s.Types[t]++
	}
	return s
}

// AddProxy — single proxy ထည့်
func AddProxy(file, proxy string) (ok bool, clean string, total int) {
	clean = Sanitize(proxy)
	if clean == "" {
		return false, "", 0
	}
	list := LoadProxies(file)
	for _, p := range list {
		if p == clean {
			return false, clean, len(list)
		}
	}
	list = append(list, clean)
	_ = SaveProxies(file, list)
	return true, clean, len(list)
}

// AddBulkResult — bulk add ရလဒ်
type AddBulkResult struct {
	Added    int
	Rejected int
	Total    int
}

// AddBulk — multiple proxies ထည့်
func AddBulk(file, text string) AddBulkResult {
	rawLines := []string{}
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		rawLines = append(rawLines, l)
	}

	existing := LoadProxies(file)
	existingSet := map[string]bool{}
	for _, p := range existing {
		existingSet[p] = true
	}

	added := 0
	valid := 0
	for _, raw := range rawLines {
		clean := Sanitize(raw)
		if clean == "" {
			continue
		}
		valid++
		if existingSet[clean] {
			continue
		}
		existing = append(existing, clean)
		existingSet[clean] = true
		added++
	}

	_ = SaveProxies(file, existing)
	return AddBulkResult{
		Added:    added,
		Rejected: len(rawLines) - valid,
		Total:    len(existing),
	}
}

// RemoveProxy — index ကနေ ဖျက်
func RemoveProxy(file string, index int) (ok bool, removed string, total int) {
	list := LoadProxies(file)
	if index < 0 || index >= len(list) {
		return false, "", len(list)
	}
	removed = list[index]
	list = append(list[:index], list[index+1:]...)
	_ = SaveProxies(file, list)
	return true, removed, len(list)
}

// ClearAll
func ClearAll(file string) error {
	return SaveProxies(file, []string{})
}
