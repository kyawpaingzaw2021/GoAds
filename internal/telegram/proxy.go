package telegram

import (
	"context"
	"fmt"
	"net"
	"net/url"

	"golang.org/x/net/proxy"
)

// ContextDialer wraps a proxy.Dialer and adds DialContext support
// (needed for gotd's DC options).
type ContextDialer struct {
	d proxy.Dialer
}

func (c *ContextDialer) Dial(network, addr string) (net.Conn, error) {
	return c.d.Dial(network, addr)
}

func (c *ContextDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	type result struct {
		conn net.Conn
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		conn, err := c.d.Dial(network, addr)
		ch <- result{conn, err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		return r.conn, r.err
	}
}

// NewProxyDialer parses a proxy URL and returns a gotd-compatible dialer.
// Supports: socks5://, socks5h://, socks4://
// Format:  socks5://user:pass@host:port  or  socks5://host:port
func NewProxyDialer(proxyURL string) (*ContextDialer, error) {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return nil, fmt.Errorf("parse proxy URL: %w", err)
	}

	var auth *proxy.Auth
	if u.User != nil {
		pass, _ := u.User.Password()
		auth = &proxy.Auth{
			User:     u.User.Username(),
			Password: pass,
		}
	}

	var base proxy.Dialer
	switch u.Scheme {
	case "socks5", "socks5h", "socks4":
		base, err = proxy.SOCKS5("tcp", u.Host, auth, proxy.Direct)
	default:
		return nil, fmt.Errorf("unsupported proxy scheme: %s", u.Scheme)
	}
	if err != nil {
		return nil, err
	}

	return &ContextDialer{d: base}, nil
}
