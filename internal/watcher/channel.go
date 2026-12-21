package watcher

import (
	"context"
	"fmt"
	"strings"

	"github.com/gotd/td/tg"
)

// resolveChannel — username → *tg.Channel
func resolveChannel(ctx context.Context, api *tg.Client, username string) (*tg.Channel, error) {
	uname := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if uname == "" {
		return nil, fmt.Errorf("empty username")
	}
	res, err := api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{
		Username: uname,
	})
	if err != nil {
		return nil, err
	}
	for _, chat := range res.Chats {
		if ch, ok := chat.(*tg.Channel); ok {
			return ch, nil
		}
	}
	return nil, fmt.Errorf("no channel for @%s", uname)
}

// messagesFromHistory — extract *tg.Message slice from any result type
func messagesFromHistory(res tg.MessagesMessagesClass) []*tg.Message {
	var msgList []tg.MessageClass
	switch m := res.(type) {
	case *tg.MessagesMessages:
		msgList = m.Messages
	case *tg.MessagesMessagesSlice:
		msgList = m.Messages
	case *tg.MessagesChannelMessages:
		msgList = m.Messages
	}
	var out []*tg.Message
	for _, msg := range msgList {
		if tm, ok := msg.(*tg.Message); ok {
			out = append(out, tm)
		}
	}
	return out
}
