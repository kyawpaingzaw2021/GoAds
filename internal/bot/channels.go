package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

// handleAddChannel — /addchannel @username
func handleAddChannel(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	chatID := update.Message.Chat.ID
	userID := strconv.FormatInt(update.Message.From.ID, 10)

	user, _ := db.GetUser(userID)
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		sendText(ctx, b, chatID, "⛔ Admin သာ", nil)
		return
	}

	parts := strings.Fields(update.Message.Text)
	if len(parts) < 2 {
		sendText(ctx, b, chatID, "Usage: <code>/addchannel @username</code>", nil)
		return
	}

	chName := strings.TrimPrefix(parts[1], "@")
	if len(chName) < 4 || len(chName) > 32 {
		sendText(ctx, b, chatID, "❌ Username length 4-32 ဖြစ်ရမယ်", nil)
		return
	}
	chName = "@" + chName

	if existing, _ := db.FindChannel(chName); existing != nil {
		sendText(ctx, b, chatID, fmt.Sprintf("⏭️ %s ရှိပြီးသား", chName), nil)
		return
	}

	if err := db.InsertChannel(chName, userID); err != nil {
		sendText(ctx, b, chatID, fmt.Sprintf("❌ %s", err.Error()), nil)
		return
	}

	all, _ := db.ListChannels()
	sendText(ctx, b, chatID, fmt.Sprintf("✅ <b>%s</b> ထည့်ပြီး\n📺 Total: <b>%d</b>", chName, len(all)), nil)
}
