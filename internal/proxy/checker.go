package proxy

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"time"

	"golang.org/x/net/proxy"
)

// CheckResult — single proxy check result
type CheckResult struct {
	Proxy   string
	OK      bool
	Latency int // ms
	Error   string
}

// CheckProxy — attempts to connect to Telegram DC via the SOCKS proxy
// Test endpoint: 149.154.167.50:443 (Telegram DC2)
func CheckProxy(ctx context.Context, proxyURL string, timeout time.Duration) CheckResult {
	res := CheckResult{Proxy: proxyURL}

	u, err := url.Parse(proxyURL)
	if err != nil {
		res.Error = "parse: " + err.Error()
		return res
	}

	var auth *proxy.Auth
	if u.User != nil {
		pass, _ := u.User.Password()
		auth = &proxy.Auth{User: u.User.Username(), Password: pass}
	}

	var dialer proxy.Dialer
	switch u.Scheme {
	case "socks5", "socks5h", "socks4":
		dialer, err = proxy.SOCKS5("tcp", u.Host, auth, proxy.Direct)
	default:
		res.Error = "unsupported scheme: " + u.Scheme
		return res
	}
	if err != nil {
		res.Error = "dialer: " + err.Error()
		return res
	}

	start := time.Now()
	checkCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	type dialResult struct {
		conn net.Conn
		err  error
	}
	ch := make(chan dialResult, 1)
	go func() {
		c, e := dialer.Dial("tcp", "149.154.167.50:443")
		ch <- dialResult{c, e}
	}()

	select {
	case <-checkCtx.Done():
		res.Error = "timeout"
		return res
	case r := <-ch:
		if r.err != nil {
			res.Error = errShortStr(r.err.Error())
			return res
		}
		_ = r.conn.Close()
		res.OK = true
		res.Latency = int(time.Since(start).Milliseconds())
		return res
	}
}

// CheckAll — checks all proxies with concurrency
func CheckAll(ctx context.Context, proxies []string, concurrency int, timeout time.Duration, onProgress func(done, total int)) []CheckResult {
	if concurrency < 1 {
		concurrency = 5
	}
	if timeout < time.Second {
		timeout = 10 * time.Second
	}

	sem := make(chan struct{}, concurrency)
	results := make([]CheckResult, len(proxies))
	done := make(chan int, len(proxies))

	for i, p := range proxies {
		go func(idx int, proxyURL string) {
			sem <- struct{}{}
			defer func() { <-sem }()
			r := CheckProxy(ctx, proxyURL, timeout)
			results[idx] = r
			done <- idx
		}(i, p)
	}

	completed := 0
	total := len(proxies)
	for completed < total {
		select {
		case <-ctx.Done():
			// ✅ Return only completed results (skip zero-value)
			return filterValidResults(results)
		case <-done:
			completed++
			if onProgress != nil {
				onProgress(completed, total)
			}
		}
	}
	return results
}

// filterValidResults — skip zero-value results (empty Proxy from cancelled CheckAll)
func filterValidResults(results []CheckResult) []CheckResult {
	var out []CheckResult
	for _, r := range results {
		if r.Proxy != "" {
			out = append(out, r)
		}
	}
	return out
}

func errShortStr(s string) string {
	if len(s) > 80 {
		return s[:80]
	}
	return s
}

func CheckResultSummary(results []CheckResult) string {
	ok, dead := 0, 0
	for _, r := range results {
		if r.OK {
			ok++
		} else {
			dead++
		}
	}
	return fmt.Sprintf("alive=%d dead=%d", ok, dead)
}
