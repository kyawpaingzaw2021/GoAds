package telegram

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gotd/td/session"
	gotelegram "github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/device"
)

// SessionsDir — {dataDir}/sessions (file-based session storage per account)
func SessionsDir() string {
	return filepath.Join(config.DataDir(), "sessions")
}

// SessionPath — {dataDir}/sessions/{phone}.session
func SessionPath(phone string) string {
	return filepath.Join(SessionsDir(), phone+".session")
}

// NewClient — creates a gotd client for the given phone + device + proxy.
func NewClient(phone string, d device.Device, proxyURL string) (*gotelegram.Client, error) {
	if err := os.MkdirAll(SessionsDir(), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir sessions: %w", err)
	}

	cfg := config.Get()
	if cfg.API.APIID == 0 || cfg.API.APIHash == "" || cfg.API.APIHash == "YOUR_API_HASH" {
		return nil, fmt.Errorf("apiId / apiHash not configured in config.json")
	}

	storage := &session.FileStorage{
		Path: SessionPath(phone),
	}

	opts := gotelegram.Options{
		SessionStorage: storage,
		Device:         DeviceConfig(d),
	}

	if proxyURL != "" {
		dialer, err := NewProxyDialer(proxyURL)
		if err != nil {
			return nil, fmt.Errorf("proxy dialer: %w", err)
		}
		// ✅ Resolver ကို သုံး၊ Dial field ကို သုံး
		opts.Resolver = dcs.Plain(dcs.PlainOptions{
			Dial: dialer.DialContext,
		})
	}

	return gotelegram.NewClient(cfg.API.APIID, cfg.API.APIHash, opts), nil
}

// SessionExists — checks if session file exists for the phone
func SessionExists(phone string) bool {
	_, err := os.Stat(SessionPath(phone))
	return err == nil
}
