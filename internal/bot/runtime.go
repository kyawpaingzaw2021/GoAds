package bot

import (
	"context"
	"sync/atomic"

	tgbot "github.com/go-telegram/bot"

	"github.com/kyawpaingzaw2021/GoAds/internal/jobs"
)

// Runtime holds shared runtime state for the bot process.
// All fields are initialized once in Run() and read-only after.
type Runtime struct {
	TG          *tgbot.Bot
	JobMgr      *jobs.Manager
	Ctx         context.Context
	Maintenance atomic.Bool // 12h proxy maintenance concurrency guard
}

// rt — single package-level runtime singleton.
// Initialized in Run() before any handler is invoked.
var rt Runtime
