// Package telegram provides MTProto client, session storage, and login flow
// for Telegram user accounts, based on github.com/gotd/td.
package telegram

import (
	"strings"

	gotelegram "github.com/gotd/td/telegram"

	"github.com/kyawpaingzaw2021/GoAds/internal/device"
)

// DeviceConfig — convert our device pool entry to gotd's DeviceConfig
func DeviceConfig(d device.Device) gotelegram.DeviceConfig {
	langPack := "android"
	if strings.HasPrefix(d.System, "iOS") {
		langPack = "ios"
	}
	return gotelegram.DeviceConfig{
		DeviceModel:    d.Model,
		SystemVersion:  d.System,
		AppVersion:     d.App,
		LangCode:       d.Lang,
		SystemLangCode: d.Lang + "-US",
		LangPack:       langPack,
	}
}
