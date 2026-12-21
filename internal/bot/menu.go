package bot

import "github.com/go-telegram/bot/models"

// ═══════════════════════════════════════════════════════════
// Reply Keyboards — Node.js replyKeyboard() 1:1
// ═══════════════════════════════════════════════════════════

func SuperAdminReplyKeyboard() *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{{Text: "▶️ Run Watcher"}, {Text: "🛑 Stop Watcher"}},
			{{Text: "🔐 Create Session"}, {Text: "🔍 Proxy Check"}},
			{{Text: "📊 Status"}, {Text: "☰ Menu"}},
		},
		ResizeKeyboard: true,
	}
}

func AdminReplyKeyboard() *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{{Text: "🔐 Create Session"}, {Text: "📊 Status"}},
			{{Text: "📈 My Stats"}, {Text: "📊 My Quota"}},
			{{Text: "☰ Menu"}},
		},
		ResizeKeyboard: true,
	}
}

func UserReplyKeyboard() *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{{Text: "🔐 Create Session"}, {Text: "📊 My Status"}},
			{{Text: "📈 My Stats"}, {Text: "📊 My Quota"}},
			{{Text: "☰ Menu"}},
		},
		ResizeKeyboard: true,
	}
}

func ReplyKeyboardFor(role string) *models.ReplyKeyboardMarkup {
	switch role {
	case "superadmin":
		return SuperAdminReplyKeyboard()
	case "admin":
		return AdminReplyKeyboard()
	default:
		return UserReplyKeyboard()
	}
}

// ═══════════════════════════════════════════════════════════
// Inline Main Menus
// ═══════════════════════════════════════════════════════════

func SuperAdminInlineMenu() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "▶️ Run Watcher", CallbackData: "run_watcher"}, {Text: "🛑 Stop Watcher", CallbackData: "stop_watcher"}},
			{{Text: "⏰ Schedule", CallbackData: "menu_schedule"}, {Text: "⚙️ Config", CallbackData: "config_menu"}, {Text: "🎯 Proxy", CallbackData: "menu_proxy"}},
			{{Text: "📱 Sessions", CallbackData: "menu_sessions"}, {Text: "👥 Users", CallbackData: "users_menu"}, {Text: "📊 Stats", CallbackData: "menu_stats"}},
			{{Text: "📺 Channels", CallbackData: "menu_channels"}, {Text: "💾 Data", CallbackData: "menu_data"}},
			{{Text: "🔙 Close", CallbackData: "close_menu"}},
		},
	}
}

func AdminInlineMenu() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "👥 Users", CallbackData: "users_menu"}},
			{{Text: "📊 Stats", CallbackData: "menu_stats"}, {Text: "📱 Sessions", CallbackData: "menu_sessions"}},
			{{Text: "📺 Channels", CallbackData: "menu_channels"}, {Text: "💾 Data", CallbackData: "menu_data"}},
			{{Text: "🔙 Close", CallbackData: "close_menu"}},
		},
	}
}

func UserInlineMenu() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "🔐 Create Session", CallbackData: "session_add"}},
			{{Text: "📈 My Stats", CallbackData: "stats_my"}, {Text: "📊 My Quota", CallbackData: "quota_own"}},
			{{Text: "📱 My Sessions", CallbackData: "sessions_my"}},
			{{Text: "🔙 Close", CallbackData: "close_menu"}},
		},
	}
}

func InlineMenuFor(role string) *models.InlineKeyboardMarkup {
	switch role {
	case "superadmin":
		return SuperAdminInlineMenu()
	case "admin":
		return AdminInlineMenu()
	default:
		return UserInlineMenu()
	}
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func BackInline(target string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "🔙 Back", CallbackData: target}},
		},
	}
}

func BackCancelInline(backTarget string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "🔙 Back", CallbackData: backTarget}, {Text: "❌ Cancel", CallbackData: "cancel"}},
		},
	}
}
