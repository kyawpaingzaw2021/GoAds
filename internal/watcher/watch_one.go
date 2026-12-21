package watcher

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/kyawpaingzaw2021/GoAds/internal/behavior"
	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/device"
	"github.com/kyawpaingzaw2021/GoAds/internal/telegram"
)

// Operations — per-account operation counts
type Operations struct {
	Joined    int
	Views     int
	Reactions int
	AdsViewed int
	Clicks    int
	AdsJoined int
	Shares    int
}

// ═══════════════════════════════════════════════════════════
// Stats accumulator — per-account channel buffer
// ═══════════════════════════════════════════════════════════

type statsAccumulator struct {
	date    string
	ownerID string
	byChan  map[string]*db.StatsDelta
}

func newStatsAccumulator(ownerID string) *statsAccumulator {
	owner := ownerID
	if owner == "" {
		owner = "unassigned"
	}
	return &statsAccumulator{
		date:    time.Now().Format("2006-01-02"),
		ownerID: owner,
		byChan:  make(map[string]*db.StatsDelta),
	}
}

func (s *statsAccumulator) get(channel string) *db.StatsDelta {
	if d, ok := s.byChan[channel]; ok {
		return d
	}
	d := &db.StatsDelta{}
	s.byChan[channel] = d
	return d
}

func (s *statsAccumulator) flush() {
	for chName, delta := range s.byChan {
		if delta.Joined == 0 && delta.Views == 0 && delta.Reactions == 0 &&
			delta.AdsViewed == 0 && delta.Clicks == 0 && delta.AdsJoined == 0 {
			continue
		}
		db.QueueStats(s.date, chName, s.ownerID, *delta)
	}
}

// ═══════════════════════════════════════════════════════════
// watchAccount — open client → auth check → watchOne → close
// ═══════════════════════════════════════════════════════════

func watchAccount(ctx context.Context, acc *db.Account, cfg *config.Config, allProfiles []*db.BehaviorProfile) (Operations, error) {
	dev := device.Device{
		Model:  acc.DeviceModel,
		System: acc.DeviceSystem,
		App:    acc.DeviceAppVersion,
		Lang:   acc.DeviceLang,
	}
	profile := behavior.PickProfileForAccount(acc, allProfiles)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	client, err := telegram.NewClient(acc.Phone, dev, acc.Proxy)
	if err != nil {
		return Operations{}, err
	}

	var ops Operations
	err = client.Run(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !status.Authorized {
			return fmt.Errorf("not authorized")
		}
		ops, err = watchOne(ctx, client.API(), cfg, profile, r, acc.OwnerID)
		return err
	})
	return ops, err
}

// ═══════════════════════════════════════════════════════════
// watchOne — orchestrator (resolve → join → view/react → ads)
// ═══════════════════════════════════════════════════════════

func watchOne(ctx context.Context, api *tg.Client, cfg *config.Config, profile behavior.Profile, r *rand.Rand, ownerID string) (Operations, error) {
	var ops Operations

	stats := newStatsAccumulator(ownerID)
	defer stats.flush()

	// 1. Load channels
	chRows, err := db.ListChannels()
	if err != nil {
		return ops, err
	}
	if len(chRows) == 0 {
		return ops, fmt.Errorf("channel list empty — add via /addchannel")
	}

	// 2. Resolve
	channels, chNameByID := resolveAllChannels(ctx, api, chRows)
	if len(channels) == 0 {
		return ops, fmt.Errorf("all channels failed to resolve")
	}

	// 3. Join
	if cfg.Features.JoinChannel {
		if err := doJoin(ctx, api, channels, chNameByID, profile, r, stats, &ops); err != nil {
			return ops, err
		}
	}

	// 4. View + React + Share (combined fetch)
	postCount := cfg.Limits.PostCount
	if postCount < 1 {
		postCount = 10
	}
	viewPct := 0
	if cfg.Features.ViewPosts.Enabled {
		viewPct = cfg.Features.ViewPosts.Percentage
	}
	reactPct := 0
	if cfg.Features.SendReaction.Enabled {
		reactPct = cfg.Features.SendReaction.Percentage
	}
	sharePct := 0
	if cfg.Features.SharePosts.Enabled {
		sharePct = cfg.Features.SharePosts.Percentage
	}

	if viewPct > 0 || reactPct > 0 || sharePct > 0 {
		if err := doViewReactShare(ctx, api, channels, chNameByID, postCount, viewPct, reactPct, sharePct, profile, r, stats, &ops); err != nil {
			return ops, err
		}
	}

	// 5. Ads
	if cfg.Features.WatchAds.Enabled {
		if err := doAds(ctx, api, channels, chNameByID, cfg.Features.WatchAds.ClickRate, profile, r, stats, &ops); err != nil {
			return ops, err
		}
	}

	return ops, nil
}

// ═══════════════════════════════════════════════════════════
// resolveAllChannels — DB channel names → *tg.Channel
// ═══════════════════════════════════════════════════════════

func resolveAllChannels(ctx context.Context, api *tg.Client, chRows []*db.Channel) ([]*tg.Channel, map[int64]string) {
	var channels []*tg.Channel
	chNameByID := make(map[int64]string)

	for _, ch := range chRows {
		ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
		c, err := resolveChannel(ctx2, api, ch.Name)
		cancel()
		if err != nil {
			log.Printf("resolve %s: %v", ch.Name, err)
			continue
		}
		channels = append(channels, c)
		chNameByID[c.ID] = ch.Name
	}
	return channels, chNameByID
}

// ═══════════════════════════════════════════════════════════
// doJoin — join target channels
// ═══════════════════════════════════════════════════════════

func doJoin(ctx context.Context, api *tg.Client, channels []*tg.Channel, chNameByID map[int64]string, profile behavior.Profile, r *rand.Rand, stats *statsAccumulator, ops *Operations) error {
	for _, ch := range channels {
		ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
		_, err := api.ChannelsJoinChannel(ctx2, &tg.ChannelsJoinChannelRequest{
			Channel: &tg.InputChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
		})
		cancel()
		if err == nil || strings.Contains(err.Error(), "USER_ALREADY_PARTICIPANT") {
			ops.Joined++
			stats.get(chNameByID[ch.ID]).Joined++
		}
		if !sleepCtx(ctx, behavior.SampleDelay(r, profile.DelayMs)) {
			return ctx.Err()
		}
	}
	return nil
}

// ═══════════════════════════════════════════════════════════
// ═══════════════════════════════════════════════════════════
// doViewReactShare — combined fetch: view%, react% of viewed, share% of viewed
// ═══════════════════════════════════════════════════════════

func doViewReactShare(ctx context.Context, api *tg.Client, channels []*tg.Channel, chNameByID map[int64]string, postCount, viewPct, reactPct, sharePct int, profile behavior.Profile, r *rand.Rand, stats *statsAccumulator, ops *Operations) error {
	reactEnabled := reactPct > 0 && len(profile.PreferredReactions) > 0
	shareEnabled := sharePct > 0

	for _, ch := range channels {
		// Fetch history ONCE per channel
		ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
		res, err := api.MessagesGetHistory(ctx2, &tg.MessagesGetHistoryRequest{
			Peer:  &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
			Limit: postCount,
		})
		cancel()
		if err != nil {
			continue
		}

		msgs := messagesFromHistory(res)
		if len(msgs) == 0 {
			continue
		}

		var viewedMsgs []*tg.Message

		// ─── View ───
		if viewPct > 0 {
			for _, msg := range msgs {
				if r.Intn(100) >= viewPct {
					continue
				}
				ctx3, cancel3 := context.WithTimeout(ctx, 10*time.Second)
				_, err := api.MessagesGetMessagesViews(ctx3, &tg.MessagesGetMessagesViewsRequest{
					Peer:      &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
					ID:        []int{msg.ID},
					Increment: true,
				})
				cancel3()
				if err == nil {
					ops.Views++
					stats.get(chNameByID[ch.ID]).Views++
					viewedMsgs = append(viewedMsgs, msg)
				}
				if !sleepCtx(ctx, behavior.SampleDelay(r, profile.ViewDelayMs)) {
					return ctx.Err()
				}
			}
		} else {
			viewedMsgs = msgs
		}

		// ─── React (on viewed posts only) ───
		if reactEnabled && len(viewedMsgs) > 0 {
			for _, msg := range viewedMsgs {
				if r.Intn(100) >= reactPct {
					continue
				}
				emoji := profile.PreferredReactions[r.Intn(len(profile.PreferredReactions))]
				ctx3, cancel3 := context.WithTimeout(ctx, 10*time.Second)
				_, err := api.MessagesSendReaction(ctx3, &tg.MessagesSendReactionRequest{
					Peer:        &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
					MsgID:       msg.ID,
					Reaction:    []tg.ReactionClass{&tg.ReactionEmoji{Emoticon: emoji}},
					AddToRecent: true,
				})
				cancel3()
				if err == nil {
					ops.Reactions++
					stats.get(chNameByID[ch.ID]).Reactions++
				}
				if !sleepCtx(ctx, behavior.SampleDelay(r, profile.DelayMs)) {
					return ctx.Err()
				}
			}
		}

		// ─── Share (forward to Saved Messages) ───
		if shareEnabled && len(viewedMsgs) > 0 {
			for _, msg := range viewedMsgs {
				if r.Intn(100) >= sharePct {
					continue
				}
				ctx3, cancel3 := context.WithTimeout(ctx, 10*time.Second)
				_, err := api.MessagesForwardMessages(ctx3, &tg.MessagesForwardMessagesRequest{
					FromPeer: &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
					ID:       []int{msg.ID},
					RandomID: []int64{r.Int63()},
					ToPeer:   &tg.InputPeerSelf{},
				})
				cancel3()
				if err == nil {
					ops.Shares++
					stats.get(chNameByID[ch.ID]).Shares++
				}
				if !sleepCtx(ctx, behavior.SampleDelay(r, profile.DelayMs)) {
					return ctx.Err()
				}
			}
		}
	}
	return nil
}

// ═══════════════════════════════════════════════════════════
// doAds — watch + click sponsored ads
// ═══════════════════════════════════════════════════════════
// doAds — watch + click + join sponsored ads
// ═══════════════════════════════════════════════════════════

func doAds(ctx context.Context, api *tg.Client, channels []*tg.Channel, chNameByID map[int64]string, clickRate float64, profile behavior.Profile, r *rand.Rand, stats *statsAccumulator, ops *Operations) error {
	for _, ch := range channels {
		ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
		res, err := api.MessagesGetSponsoredMessages(ctx2, &tg.MessagesGetSponsoredMessagesRequest{
			Peer: &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
		})
		cancel()
		if err != nil {
			continue
		}

		var ads []tg.SponsoredMessage
		idx := newAdPeerIndex()
		switch m := res.(type) {
		case *tg.MessagesSponsoredMessages:
			ads = m.Messages
			idx = buildAdPeerIndex(m.Chats, m.Users)
		case *tg.MessagesSponsoredMessagesEmpty:
		}

		for _, ad := range ads {
			ops.AdsViewed++
			stats.get(chNameByID[ch.ID]).AdsViewed++

			// ─── Click ───
			clicked := false
			if r.Float64() < clickRate {
				ctx3, cancel3 := context.WithTimeout(ctx, 10*time.Second)
				_, err := api.MessagesClickSponsoredMessage(ctx3, &tg.MessagesClickSponsoredMessageRequest{
					RandomID: ad.RandomID,
				})
				cancel3()
				if err == nil {
					clicked = true
					ops.Clicks++
					stats.get(chNameByID[ch.ID]).Clicks++
				}
			}

			// ─── Ad Join (click → join advertised channel / bot / invite) ───
			if clicked && ad.URL != "" {
				joined, kind := doAdJoin(ctx, api, ad, idx, profile, r)
				if joined {
					ops.AdsJoined++
					stats.get(chNameByID[ch.ID]).AdsJoined++
				}
				if kind != "" {
					log.Printf("ad_join: kind=%s ok=%v url=%s", kind, joined, ad.URL)
				}
				if !sleepCtx(ctx, behavior.SampleDelay(r, profile.DelayMs)) {
					return ctx.Err()
				}
			}

			if !sleepCtx(ctx, behavior.SampleDelay(r, profile.DelayMs)) {
				return ctx.Err()
			}
		}
	}
	return nil
}

// ═══════════════════════════════════════════════════════════
// Ad join helpers (Layer 234: target comes from ad.URL, not FromID/ChatInvite)
// ═══════════════════════════════════════════════════════════

type adTarget struct {
	kind       string // "invite" | "channel" | "bot"
	username   string
	inviteHash string
	startParam string
}

// parseAdURL — t.me / telegram.me / tg:// links → joinable target
func parseAdURL(raw string) (*adTarget, bool) {
	if raw == "" {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, false
	}
	host := strings.ToLower(u.Host)
	switch host {
	case "t.me", "www.t.me", "telegram.me", "www.telegram.me", "telegram.dog":
		p := strings.Trim(u.Path, "/")
		if p == "" {
			return nil, false
		}
		// private invite: t.me/+hash  or  t.me/joinchat/hash
		if strings.HasPrefix(p, "+") && len(p) > 1 {
			return &adTarget{kind: "invite", inviteHash: p[1:]}, true
		}
		if strings.HasPrefix(p, "joinchat/") {
			if h := strings.TrimPrefix(p, "joinchat/"); h != "" {
				return &adTarget{kind: "invite", inviteHash: h}, true
			}
			return nil, false
		}
		username := strings.SplitN(p, "/", 2)[0]
		if username == "" {
			return nil, false
		}
		if sp := u.Query().Get("start"); sp != "" {
			return &adTarget{kind: "bot", username: username, startParam: sp}, true
		}
		return &adTarget{kind: "channel", username: username}, true
	}
	if strings.EqualFold(u.Scheme, "tg") {
		q := u.Query()
		switch strings.ToLower(u.Host) {
		case "resolve":
			dom := q.Get("domain")
			if dom == "" {
				return nil, false
			}
			if sp := q.Get("start"); sp != "" {
				return &adTarget{kind: "bot", username: dom, startParam: sp}, true
			}
			return &adTarget{kind: "channel", username: dom}, true
		case "join":
			if h := q.Get("invite"); h != "" {
				return &adTarget{kind: "invite", inviteHash: h}, true
			}
		}
	}
	return nil, false
}

// adPeerIndex — username → channel / user from MessagesSponsoredMessages.Chats/Users
type adPeerIndex struct {
	channels map[string]*tg.Channel
	users    map[string]*tg.User
}

func newAdPeerIndex() *adPeerIndex {
	return &adPeerIndex{
		channels: map[string]*tg.Channel{},
		users:    map[string]*tg.User{},
	}
}

func buildAdPeerIndex(chats []tg.ChatClass, users []tg.UserClass) *adPeerIndex {
	idx := newAdPeerIndex()
	for _, c := range chats {
		if ch, ok := c.(*tg.Channel); ok && ch.Username != "" {
			idx.channels[strings.ToLower(ch.Username)] = ch
		}
	}
	for _, u := range users {
		if usr, ok := u.(*tg.User); ok && usr.Username != "" {
			idx.users[strings.ToLower(usr.Username)] = usr
		}
	}
	return idx
}

// doAdJoin — join the advertised channel/bot (probability from behavior profile)
func doAdJoin(ctx context.Context, api *tg.Client, ad tg.SponsoredMessage, idx *adPeerIndex, profile behavior.Profile, r *rand.Rand) (bool, string) {
	target, ok := parseAdURL(ad.URL)
	if !ok {
		return false, ""
	}

	switch target.kind {
	case "invite":
		if r.Float64() >= profile.AdJoinChannelProbability {
			return false, "invite"
		}
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err := api.MessagesImportChatInvite(c, target.inviteHash)
		cancel()
		return isJoinOK(err), "invite"

	case "bot":
		bot := idx.users[strings.ToLower(target.username)]
		if bot == nil || !bot.Bot {
			bot = resolveBot(ctx, api, target.username)
		}
		if bot == nil {
			return false, "bot"
		}
		if r.Float64() >= profile.AdJoinBotProbability {
			return false, "bot"
		}
		return startBot(ctx, api, bot, target.startParam, r), "bot"

	case "channel":
		ch := idx.channels[strings.ToLower(target.username)]
		if ch == nil {
			// could be a bot link without ?start
			if b := idx.users[strings.ToLower(target.username)]; b != nil && b.Bot {
				if r.Float64() >= profile.AdJoinBotProbability {
					return false, "bot"
				}
				return startBot(ctx, api, b, target.startParam, r), "bot"
			}
			c, cancel := context.WithTimeout(ctx, 10*time.Second)
			res, err := api.ContactsResolveUsername(c, &tg.ContactsResolveUsernameRequest{
				Username: target.username,
			})
			cancel()
			if err != nil {
				return false, "channel"
			}
			for _, cc := range res.Chats {
				if cch, ok := cc.(*tg.Channel); ok {
					ch = cch
					break
				}
			}
			if ch == nil {
				for _, uu := range res.Users {
					if u, ok := uu.(*tg.User); ok && u.Bot {
						if r.Float64() >= profile.AdJoinBotProbability {
							return false, "bot"
						}
						return startBot(ctx, api, u, target.startParam, r), "bot"
					}
				}
				return false, "channel"
			}
		}
		if r.Float64() >= profile.AdJoinChannelProbability {
			return false, "channel"
		}
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err := api.ChannelsJoinChannel(c, &tg.ChannelsJoinChannelRequest{
			Channel: &tg.InputChannel{ChannelID: ch.ID, AccessHash: ch.AccessHash},
		})
		cancel()
		return isJoinOK(err), "channel"
	}
	return false, ""
}

func resolveBot(ctx context.Context, api *tg.Client, username string) *tg.User {
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	res, err := api.ContactsResolveUsername(c, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return nil
	}
	for _, uu := range res.Users {
		if u, ok := uu.(*tg.User); ok && u.Bot {
			return u
		}
	}
	return nil
}

func startBot(ctx context.Context, api *tg.Client, bot *tg.User, startParam string, r *rand.Rand) bool {
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := api.MessagesStartBot(c, &tg.MessagesStartBotRequest{
		Bot:        &tg.InputUser{UserID: bot.ID, AccessHash: bot.AccessHash},
		Peer:       &tg.InputPeerUser{UserID: bot.ID, AccessHash: bot.AccessHash},
		RandomID:   r.Int63(),
		StartParam: startParam,
	})
	return err == nil
}

func isJoinOK(err error) bool {
	if err == nil {
		return true
	}
	return strings.Contains(strings.ToUpper(err.Error()), "USER_ALREADY_PARTICIPANT")
}



// ═══════════════════════════════════════════════════════════
// sleepCtx — context-aware sleep
// ═══════════════════════════════════════════════════════════

func sleepCtx(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
