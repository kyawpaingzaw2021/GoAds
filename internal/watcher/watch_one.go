package watcher

import (
	"context"
	"fmt"
	"log"
	"math/rand"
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

	// 4. View + React (combined fetch)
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

	if viewPct > 0 || reactPct > 0 {
		if err := doViewAndReact(ctx, api, channels, chNameByID, postCount, viewPct, reactPct, profile, r, stats, &ops); err != nil {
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
// doViewAndReact — combined fetch: view% of posts, react% of viewed
// ═══════════════════════════════════════════════════════════

func doViewAndReact(ctx context.Context, api *tg.Client, channels []*tg.Channel, chNameByID map[int64]string, postCount, viewPct, reactPct int, profile behavior.Profile, r *rand.Rand, stats *statsAccumulator, ops *Operations) error {
	reactEnabled := reactPct > 0 && len(profile.PreferredReactions) > 0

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
			// No view → treat all fetched as "viewed" for reaction purposes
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
	}
	return nil
}

// ═══════════════════════════════════════════════════════════
// doAds — watch + click sponsored ads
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
		switch m := res.(type) {
		case *tg.MessagesSponsoredMessages:
			ads = m.Messages
		case *tg.MessagesSponsoredMessagesEmpty:
		}

		for _, ad := range ads {
			ops.AdsViewed++
			stats.get(chNameByID[ch.ID]).AdsViewed++

			if r.Float64() < clickRate {
				ctx3, cancel3 := context.WithTimeout(ctx, 10*time.Second)
				_, err := api.MessagesClickSponsoredMessage(ctx3, &tg.MessagesClickSponsoredMessageRequest{
					RandomID: ad.RandomID,
				})
				cancel3()
				if err == nil {
					ops.Clicks++
					stats.get(chNameByID[ch.ID]).Clicks++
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
