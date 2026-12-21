package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// ═══════════════════════════════════════════════════════════
// Config structs (Node.js config.json ရဲ့ 1:1 mapping)
// ═══════════════════════════════════════════════════════════

type API struct {
	APIID   int    `json:"apiId"`
	APIHash string `json:"apiHash"`
}

type Bot struct {
	Token         string  `json:"token"`
	SuperAdminIDs []int64 `json:"superAdminIds"`
	AdminIDs      []int64 `json:"adminIds"`
}

type ViewPosts struct {
	Enabled    bool `json:"enabled"`
	Percentage int  `json:"percentage"`
}

type SendReaction struct {
	Enabled    bool `json:"enabled"`
	Percentage int  `json:"percentage"`
}

type WatchAds struct {
	Enabled   bool    `json:"enabled"`
	ClickRate float64 `json:"clickRate"`
}

type SharePosts struct {
	Enabled    bool `json:"enabled"`
	Percentage int  `json:"percentage"`
}

type Features struct {
	JoinChannel  bool         `json:"joinChannel"`
	ViewPosts    ViewPosts    `json:"viewPosts"`
	SendReaction SendReaction `json:"sendReaction"`
	WatchAds     WatchAds     `json:"watchAds"`
	SharePosts   SharePosts   `json:"sharePosts"`
}

type Limits struct {
	PostCount int `json:"postCount"`
}

type Batch struct {
	Concurrency int `json:"concurrency"`
}

type Proxy struct {
	Concurrency int `json:"concurrency"`
	Timeout     int `json:"timeout"`
}

type Schedule struct {
	Enabled  bool `json:"enabled"`
	Interval int  `json:"interval"`
}

type Targets struct {
	Channels []string `json:"channels"`
}

type Config struct {
	API      API      `json:"api"`
	Bot      Bot      `json:"bot"`
	Features Features `json:"features"`
	Limits   Limits   `json:"limits"`
	Batch    Batch    `json:"batch"`
	Proxy    Proxy    `json:"proxy"`
	Schedule Schedule `json:"schedule"`
	Targets  Targets  `json:"targets"`
}

// ═══════════════════════════════════════════════════════════
// Global state (mutex-protected)
// ═══════════════════════════════════════════════════════════

var (
	mu       sync.RWMutex
	current  *Config
	configFn string
	dataDir  string
)

// Paths — Node.js getPath() equivalent
var (
	proxiesFile      string
	proxyLatencyFile string
	accountsFile     string
	usersFile        string
	backupDir        string
	exportDir        string
)

// ═══════════════════════════════════════════════════════════
// Path resolution
// ═══════════════════════════════════════════════════════════

// getProjectRoot က binary ရဲ့ parent directory ကို ရှာတယ်
// (Node.js: __dirname/../.. လိုမျိုး)
func getProjectRoot() string {
	// executable ရဲ့ path
	exe, err := os.Executable()
	if err != nil {
		// fallback: working dir
		wd, _ := os.Getwd()
		return wd
	}
	// bin/bot → parent → project root
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	return dir
}

// Init ကို main() ရဲ့ အစမှာ ခေါ်ရမယ်
func Init() error {
	root := getProjectRoot()

	// .env load
	// (godotenv ကို main.go မှာ ခေါ်ထားပြီးသား ဖြစ်နိုင်တယ်)

	// DATA_DIR — env or default
	dataDir = os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join(root, "data")
	}
	if !filepath.IsAbs(dataDir) {
		dataDir = filepath.Join(root, dataDir)
	}

	// dirs ဖန်တီး
	os.MkdirAll(dataDir, 0o755)
	backupDir = filepath.Join(dataDir, "backups")
	exportDir = filepath.Join(dataDir, "exports")
	os.MkdirAll(backupDir, 0o755)
	os.MkdirAll(exportDir, 0o755)

	// file paths
	proxiesFile = filepath.Join(dataDir, "proxies.txt")
	proxyLatencyFile = filepath.Join(dataDir, "proxy_latency.json")
	accountsFile = filepath.Join(dataDir, "accounts.json")
	usersFile = filepath.Join(dataDir, "users.json")

	// config.json
	configFn = filepath.Join(root, "config.json")

	return Load()
}

// ═══════════════════════════════════════════════════════════
// Load / Save
// ═══════════════════════════════════════════════════════════

func Load() error {
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(configFn)
	if err != nil {
		return fmt.Errorf("read config.json: %w", err)
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return fmt.Errorf("parse config.json: %w", err)
	}

	// defaults (Node.js healthcheck နဲ့ တူတူ)
	if c.Batch.Concurrency <= 0 {
		c.Batch.Concurrency = 15
	}
	if c.Proxy.Concurrency <= 0 {
		c.Proxy.Concurrency = 5
	}
	if c.Proxy.Timeout <= 0 {
		c.Proxy.Timeout = 10000
	}
	if c.Limits.PostCount <= 0 {
		c.Limits.PostCount = 10
	}

	current = &c
	return nil
}

// Save ကို config ပြောင်းတိုင်း ခေါ်ရမယ်
func Save(c *Config) error {
	mu.Lock()
	defer mu.Unlock()

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(configFn, data, 0o644); err != nil {
		return err
	}
	current = c
	return nil
}

// ═══════════════════════════════════════════════════════════
// Read accessors — handlers တွေက ဒါတွေကို သုံးမယ်
// ═══════════════════════════════════════════════════════════

func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	if current == nil {
		return &Config{}
	}
	// copy ပြန်ပေး — caller က mutate မလုပ်နိုင်အောင်
	cp := *current
	return &cp
}

// Hot-reload — SIGHUP or admin command ကနေ ခေါ်နိုင်တယ်
func Reload() error {
	return Load()
}

// ═══════════════════════════════════════════════════════════
// Path getters
// ═══════════════════════════════════════════════════════════

func DataDir() string          { return dataDir }
func BackupDir() string        { return backupDir }
func ExportDir() string        { return exportDir }
func ProxiesFile() string      { return proxiesFile }
func ProxyLatencyFile() string { return proxyLatencyFile }
func AccountsFile() string     { return accountsFile }
func UsersFile() string        { return usersFile }
func ProjectRoot() string      { return getProjectRoot() }
