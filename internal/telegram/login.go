package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"

	"github.com/kyawpaingzaw2021/GoAds/internal/device"
)

const LoginTimeout = 30 * time.Second

// ═══════════════════════════════════════════════════════════
// SendCode — Step 1: request verification code
// ═══════════════════════════════════════════════════════════

type SendCodeResult struct {
	PhoneCodeHash string
	Type          string
	Timeout       int
	NextType      string
}

func SendCode(ctx context.Context, phone string, d device.Device, proxyURL string) (*SendCodeResult, error) {
	client, err := NewClient(phone, d, proxyURL)
	if err != nil {
		return nil, err
	}

	runCtx, cancel := context.WithTimeout(ctx, LoginTimeout)
	defer cancel()

	var res SendCodeResult
	err = client.Run(runCtx, func(ctx context.Context) error {
		sent, err := client.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
		if err != nil {
			return err
		}

		switch s := sent.(type) {
		case *tg.AuthSentCode:
			res.PhoneCodeHash = s.PhoneCodeHash
			res.Timeout = s.Timeout
			res.Type = sentCodeTypeName(s.Type)
			if nt, ok := s.GetNextType(); ok {
				res.NextType = authCodeTypeName(nt)
			}
			return nil
		case *tg.AuthSentCodeSuccess:
			return fmt.Errorf("already authorized (session exists)")
		default:
			return fmt.Errorf("unexpected sent code type: %T", sent)
		}
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func sentCodeTypeName(t tg.AuthSentCodeTypeClass) string {
	switch t.(type) {
	case *tg.AuthSentCodeTypeApp:
		return "app"
	case *tg.AuthSentCodeTypeSMS:
		return "sms"
	case *tg.AuthSentCodeTypeCall:
		return "call"
	case *tg.AuthSentCodeTypeFlashCall:
		return "flash_call"
	case *tg.AuthSentCodeTypeMissedCall:
		return "missed_call"
	case *tg.AuthSentCodeTypeFragmentSMS:
		return "fragment_sms"
	default:
		return "unknown"
	}
}

func authCodeTypeName(t tg.AuthCodeTypeClass) string {
	switch t.(type) {
	case *tg.AuthCodeTypeSMS:
		return "sms"
	case *tg.AuthCodeTypeCall:
		return "call"
	case *tg.AuthCodeTypeFlashCall:
		return "flash_call"
	case *tg.AuthCodeTypeMissedCall:
		return "missed_call"
	case *tg.AuthCodeTypeFragmentSMS:
		return "fragment_sms"
	default:
		return "unknown"
	}
}

// ═══════════════════════════════════════════════════════════
// SignIn — Step 2: verify code
// ═══════════════════════════════════════════════════════════

type SignInResult struct {
	Success        bool
	PasswordNeeded bool
	SignUpRequired bool
}

func SignIn(ctx context.Context, phone, code, codeHash string, d device.Device, proxyURL string) (*SignInResult, error) {
	client, err := NewClient(phone, d, proxyURL)
	if err != nil {
		return nil, err
	}

	runCtx, cancel := context.WithTimeout(ctx, LoginTimeout)
	defer cancel()

	res := &SignInResult{}
	err = client.Run(runCtx, func(ctx context.Context) error {
		// ✅ SignIn က (int64, *tg.AuthAuthorization, error) ပြန်တယ်
		_, err := client.Auth().SignIn(ctx, phone, code, codeHash)
		if err == nil {
			res.Success = true
			return nil
		}
		if errors.Is(err, auth.ErrPasswordAuthNeeded) || strings.Contains(err.Error(), "SESSION_PASSWORD_NEEDED") {
			res.PasswordNeeded = true
			return nil
		}
		var signUpErr *auth.SignUpRequired
		if errors.As(err, &signUpErr) || strings.Contains(err.Error(), "PHONE_NUMBER_UNOCCUPIED") {
			res.SignUpRequired = true
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ═══════════════════════════════════════════════════════════
// Password — Step 3: 2FA
// ═══════════════════════════════════════════════════════════

func Password(ctx context.Context, phone, password string, d device.Device, proxyURL string) error {
	client, err := NewClient(phone, d, proxyURL)
	if err != nil {
		return err
	}

	runCtx, cancel := context.WithTimeout(ctx, LoginTimeout)
	defer cancel()

	return client.Run(runCtx, func(ctx context.Context) error {
		// ✅ Password က (*tg.AuthAuthorization, error) ပြန်တယ်
		_, err := client.Auth().Password(ctx, password)
		return err
	})
}

// ═══════════════════════════════════════════════════════════
// IsAuthorized
// ═══════════════════════════════════════════════════════════

func IsAuthorized(ctx context.Context, phone string, d device.Device, proxyURL string) (bool, int64, error) {
	if !SessionExists(phone) {
		return false, 0, nil
	}

	client, err := NewClient(phone, d, proxyURL)
	if err != nil {
		return false, 0, err
	}

	runCtx, cancel := context.WithTimeout(ctx, LoginTimeout)
	defer cancel()

	var (
		authorized bool
		userID     int64
	)
	err = client.Run(runCtx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !status.Authorized {
			return nil
		}
		self, err := client.Self(ctx)
		if err != nil {
			return err
		}
		authorized = true
		userID = self.ID
		return nil
	})
	return authorized, userID, err
}
