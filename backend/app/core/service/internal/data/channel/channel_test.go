package channel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/notify"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	_ "modernc.org/sqlite"

	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/enttest"
	"go-wind-shop/app/core/service/internal/data/ent/notificationchannel"
	appViewer "go-wind-shop/pkg/entgo/viewer"
	"go-wind-shop/pkg/mailer"
)

var channelTestDBCounter int64

type channelTestEnv struct {
	client *ent.Client
	repo   *data.NotificationChannelRepo
	ctx    context.Context
}

func newChannelTestEnv(t *testing.T) *channelTestEnv {
	t.Helper()
	seq := atomic.AddInt64(&channelTestDBCounter, 1)
	dsn := fmt.Sprintf("file:ch_%d_%s?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", seq, strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	entClient := entCrud.NewEntClient(client, nil)
	bctx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NewStdLogger())
	repo := data.NewNotificationChannelRepo(bctx, entClient)
	ctx := viewer.WithContext(context.Background(), appViewer.NewSystemViewer())

	return &channelTestEnv{
		client: client,
		repo:   repo,
		ctx:    ctx,
	}
}

// closedLocalAddr returns an unreachable 127.0.0.1:port address for offline failure tests.
func closedLocalPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen tcp: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestRegistryAndStripSentinel(t *testing.T) {
	reg := NewRegistry()
	if _, ok := reg.Sender(notifyV1.Channel_INTERNAL); ok {
		t.Fatal("empty registry should not return sender")
	}

	s := NewInternalChannelSender()
	reg.Register(s)
	got, ok := reg.Sender(notifyV1.Channel_INTERNAL)
	if !ok || got != s {
		t.Fatalf("expected registered sender, got (%v, %v)", got, ok)
	}

	err := fmt.Errorf("%w: bad target", notify.ErrNotConfigured)
	if stripped := stripNotifySentinel(err); stripped != "bad target" {
		t.Fatalf("stripNotifySentinel = %q, want %q", stripped, "bad target")
	}
}

func TestInternalChannelSender(t *testing.T) {
	s := NewInternalChannelSender()
	if s.Channel() != notifyV1.Channel_INTERNAL {
		t.Fatalf("Channel() = %v, want INTERNAL", s.Channel())
	}

	if _, err := s.Send(context.Background(), nil); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("nil req err = %v, want ErrChannelNotConfigured", err)
	}
	if _, err := s.Send(context.Background(), &SendRequest{Target: "not-a-number"}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("invalid target err = %v, want ErrChannelNotConfigured", err)
	}
	if receipt, err := s.Send(context.Background(), &SendRequest{RecipientUserID: 42}); err != nil || receipt == nil {
		t.Fatalf("RecipientUserID send = (%v, %v), want (non-nil, nil)", receipt, err)
	}
	if receipt, err := s.Send(context.Background(), &SendRequest{Target: "1001"}); err != nil || receipt == nil {
		t.Fatalf("numeric Target send = (%v, %v), want (non-nil, nil)", receipt, err)
	}
}

func TestEmailSenderHelpers(t *testing.T) {
	cases := []struct {
		name    string
		account *data.SmtpAccount
		wantTLS string
		wantPt  int
	}{
		{"ssl", &data.SmtpAccount{Host: "h", Port: 465, From: "a@b", TlsMode: "SSL"}, "ssl", 465},
		{"none", &data.SmtpAccount{Host: "h", Port: 25, From: "a@b", TlsMode: "NONE"}, "none", 25},
		{"default", &data.SmtpAccount{Host: "h", Port: 0, From: "a@b", TlsMode: "WEIRD"}, "starttls", 587},
	}
	for _, tc := range cases {
		cfg := smtpConfigOf(tc.account)
		if cfg.TLSMode != tc.wantTLS || cfg.Port != tc.wantPt {
			t.Errorf("%s: got tls=%s port=%d, want tls=%s port=%d", tc.name, cfg.TLSMode, cfg.Port, tc.wantTLS, tc.wantPt)
		}
	}

	if err := checkUsable(mailer.Config{}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("empty mailer config should return ErrChannelNotConfigured, got %v", err)
	}
	if err := checkUsable(mailer.Config{Host: "smtp.example.com", From: "no-reply@example.com"}); err != nil {
		t.Fatalf("valid mailer config should pass, got %v", err)
	}

	t.Setenv("SITE_URL", "https://shop.example.com/")
	htmlBody := buildEmailHTML("<Title>", "line1\nline2 & <tag>")
	if !strings.Contains(htmlBody, "&lt;Title&gt;") ||
		!strings.Contains(htmlBody, "line1<br/>line2 &amp; &lt;tag&gt;") ||
		!strings.Contains(htmlBody, "https://shop.example.com") {
		t.Fatalf("unexpected html body: %s", htmlBody)
	}

	t.Setenv("SITE_URL", "")
	htmlNoSite := buildEmailHTML("Hello", "Body")
	if strings.Contains(htmlNoSite, "<a href=") {
		t.Fatalf("expected no link when SITE_URL is empty: %s", htmlNoSite)
	}
}

func TestEmailSender(t *testing.T) {
	env := newChannelTestEnv(t)
	s := NewEmailSender(env.repo)
	if s.Channel() != notifyV1.Channel_EMAIL {
		t.Fatalf("Channel() = %v, want EMAIL", s.Channel())
	}

	// Empty / nil target
	if _, err := s.Send(env.ctx, nil); err == nil {
		t.Fatal("nil req should fail")
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: ""}); err == nil {
		t.Fatal("empty target should fail")
	}

	// Ensure env fallback is clear
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_FROM", "")

	// No enabled channel and no env fallback -> ErrChannelNotConfigured
	if err := s.Precheck(env.ctx, 0); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(0) without config = %v, want ErrChannelNotConfigured", err)
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: "u@example.com", Title: "t"}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Send without config = %v, want ErrChannelNotConfigured", err)
	}

	// Env fallback active when DB has no email channel
	closedPort := closedLocalPort(t)
	t.Setenv("SMTP_HOST", "127.0.0.1")
	t.Setenv("SMTP_PORT", fmt.Sprintf("%d", closedPort))
	t.Setenv("SMTP_FROM", "from@example.com")
	if err := s.Precheck(env.ctx, 0); err != nil {
		t.Fatalf("Precheck(0) with env fallback = %v, want nil", err)
	}
	receipt, err := s.Send(env.ctx, &SendRequest{Target: "u@example.com", Title: "t", Content: "c"})
	if err == nil || receipt != nil {
		t.Fatalf("Send via env fallback to closed port = (%v, %v), want (nil, err)", receipt, err)
	}

	// Non-existent explicit channel
	if err := s.Precheck(env.ctx, 99999); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(99999) = %v, want ErrChannelNotConfigured", err)
	}

	// Wrong type channel (WEBHOOK)
	whRow := env.client.NotificationChannel.Create().
		SetName("wh").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SetWebhookURL("https://example.com/hook").
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, whRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck wrong type = %v, want ErrChannelNotConfigured", err)
	}

	// Disabled EMAIL channel
	disabledRow := env.client.NotificationChannel.Create().
		SetName("email-off").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOff).
		SetSMTPHost("127.0.0.1").
		SetSMTPPort(uint32(closedPort)).
		SetSMTPFrom("from@example.com").
		SetSMTPTLS(notificationchannel.SMTPTLSNone).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, disabledRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck disabled = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled EMAIL channel (incomplete -> checkUsable fails)
	incompleteRow := env.client.NotificationChannel.Create().
		SetName("email-empty").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, incompleteRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck incomplete = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled EMAIL channel with valid fields pointing to closed port
	enabledRow := env.client.NotificationChannel.Create().
		SetName("email-on").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SetSMTPHost("127.0.0.1").
		SetSMTPPort(uint32(closedPort)).
		SetSMTPFrom("from@example.com").
		SetSMTPTLS(notificationchannel.SMTPTLSNone).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, enabledRow.ID); err != nil {
		t.Fatalf("Precheck enabled = %v, want nil", err)
	}
	receipt, err = s.Send(env.ctx, &SendRequest{
		ChannelID: enabledRow.ID,
		Target:    "u@example.com",
		Title:     "Hello",
		Content:   "World",
	})
	if err == nil || receipt == nil || receipt.ChannelID != enabledRow.ID {
		t.Fatalf("Send explicit email to closed port = (%v, %v), want (ChannelID=%d, err)", receipt, err, enabledRow.ID)
	}
}

func TestSmsSender(t *testing.T) {
	env := newChannelTestEnv(t)
	s := NewSmsSender(env.repo)
	if s.Channel() != notifyV1.Channel_SMS {
		t.Fatalf("Channel() = %v, want SMS", s.Channel())
	}

	if _, err := s.Send(env.ctx, nil); err == nil {
		t.Fatal("nil req should fail")
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: ""}); err == nil {
		t.Fatal("empty target should fail")
	}

	// No enabled channel
	if err := s.Precheck(env.ctx, 0); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(0) = %v, want ErrChannelNotConfigured", err)
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: "13800138000", Params: map[string]string{"code": "123456"}}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Send without channel = %v, want ErrChannelNotConfigured", err)
	}

	// Explicit not found
	if err := s.Precheck(env.ctx, 99999); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(99999) = %v, want ErrChannelNotConfigured", err)
	}

	// Wrong type
	whRow := env.client.NotificationChannel.Create().
		SetName("wh").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, whRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck wrong type = %v, want ErrChannelNotConfigured", err)
	}

	// Disabled SMS
	offRow := env.client.NotificationChannel.Create().
		SetName("sms-off").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOff).
		SetSmsProvider(notificationchannel.SmsProviderAliyun).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, offRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck disabled = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled SMS missing required credentials -> Precheck fails with ErrChannelNotConfigured
	incompleteRow := env.client.NotificationChannel.Create().
		SetName("sms-incomplete").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOn).
		SetSmsProvider(notificationchannel.SmsProviderAliyun).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, incompleteRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck incomplete = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled SMS with invalid provider -> sms.New fails on Send, returning receipt with ChannelID
	badProviderRow := env.client.NotificationChannel.Create().
		SetName("sms-aliyun").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOn).
		SetSmsProvider(notificationchannel.SmsProviderAliyun).
		SetSmsAccessKeyID("ak").
		SetSmsAccessSecret("sk").
		SetSmsSignName("sign").
		SetSmsTemplateCode("SMS_123").
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, badProviderRow.ID); err != nil {
		t.Fatalf("Precheck valid aliyun = %v, want nil", err)
	}
	// Self-pick (channelID=0) hits GetFirstEnabledSmsChannel; invalid phone number triggers ErrNotConfigured wrap
	receipt, err := s.Send(env.ctx, &SendRequest{
		Target: "not-a-phone",
		Params: map[string]string{"code": "123456"},
	})
	if err == nil || receipt == nil {
		t.Fatalf("Send with invalid phone = (%v, %v), want (non-nil receipt, err)", receipt, err)
	}

	// Test wrapSendFailure directly
	if err := s.wrapSendFailure(7, fmt.Errorf("%w: invalid phone", notify.ErrNotConfigured)); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("wrapSendFailure ErrNotConfigured = %v, want ErrChannelNotConfigured", err)
	}
	if err := s.wrapSendFailure(7, errors.New("boom")); err == nil || errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("wrapSendFailure generic = %v, want plain wrapped error", err)
	}

	// Test smsConfigOf
	cfg := smsConfigOf(&data.SmsAccount{
		Provider:     "ALIYUN",
		AccessKeyID:  "ak",
		AccessSecret: "sk",
		SignName:     "sign",
		TemplateCode: "tpl",
		AppID:        "app",
		Region:       "cn-hangzhou",
	})
	if cfg.Provider != "ALIYUN" || cfg.AccessKeyID != "ak" || cfg.Region != "cn-hangzhou" {
		t.Fatalf("unexpected smsConfigOf: %+v", cfg)
	}
}

func TestWebhookSender(t *testing.T) {
	env := newChannelTestEnv(t)

	// allowPrivateWebhook checks exact "1"
	t.Setenv(EnvAllowPrivateWebhook, "")
	if allowPrivateWebhook() {
		t.Fatal("empty env should not allow private webhook")
	}
	t.Setenv(EnvAllowPrivateWebhook, "true")
	if allowPrivateWebhook() {
		t.Fatal(`"true" should not allow private webhook`)
	}
	t.Setenv(EnvAllowPrivateWebhook, "1")
	if !allowPrivateWebhook() {
		t.Fatal(`"1" should allow private webhook`)
	}

	s := NewWebhookSender(env.repo)
	if s.Channel() != notifyV1.Channel_WEBHOOK {
		t.Fatalf("Channel() = %v, want WEBHOOK", s.Channel())
	}

	if _, err := s.Send(env.ctx, nil); err == nil {
		t.Fatal("nil req should fail")
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: ""}); err == nil {
		t.Fatal("empty target should fail")
	}

	// No enabled webhook
	if err := s.Precheck(env.ctx, 0); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(0) = %v, want ErrChannelNotConfigured", err)
	}
	if _, err := s.Send(env.ctx, &SendRequest{Target: "http://example.com"}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Send without channel = %v, want ErrChannelNotConfigured", err)
	}

	// Explicit not found
	if err := s.Precheck(env.ctx, 99999); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(99999) = %v, want ErrChannelNotConfigured", err)
	}

	// Disabled webhook
	offRow := env.client.NotificationChannel.Create().
		SetName("wh-off").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOff).
		SetWebhookURL("https://example.com/hook").
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, offRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck disabled = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled webhook without URL
	noURLRow := env.client.NotificationChannel.Create().
		SetName("wh-nourl").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, noURLRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck empty url = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled webhook with invalid payload template
	badTplRow := env.client.NotificationChannel.Create().
		SetName("wh-badtpl").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SetWebhookURL("https://example.com/hook").
		SetWebhookPayloadTemplate("{not-valid-json").
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, badTplRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck bad template = %v, want ErrChannelNotConfigured", err)
	}

	// Mock HTTP server for real offline delivery
	var lastStatus int32 = http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(int(atomic.LoadInt32(&lastStatus)))
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	// Enabled webhook (self-pick hits this if we make it first, or explicit)
	okRow := env.client.NotificationChannel.Create().
		SetName("wh-ok").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SetWebhookURL(srv.URL).
		SetWebhookSignStyle(notificationchannel.WebhookSignStyleCustom).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, okRow.ID); err != nil {
		t.Fatalf("Precheck valid webhook = %v, want nil", err)
	}

	receipt, err := s.Send(env.ctx, &SendRequest{
		ChannelID:       okRow.ID,
		Target:          srv.URL,
		Title:           "Order Paid",
		Content:         "Order #123 paid",
		RecipientUserID: 7,
		RelatedID:       123,
		EventType:       notifyV1.EventType_INTERNAL_MESSAGE,
	})
	if err != nil || receipt == nil || receipt.ChannelID != okRow.ID {
		t.Fatalf("Send valid webhook = (%v, %v), want (ChannelID=%d, nil)", receipt, err, okRow.ID)
	}

	// Remote 500 error returns receipt with ChannelID and non-nil error
	atomic.StoreInt32(&lastStatus, http.StatusInternalServerError)
	receipt, err = s.Send(env.ctx, &SendRequest{
		ChannelID: okRow.ID,
		Target:    srv.URL,
		Title:     "Fail",
		Content:   "Body",
	})
	if err == nil || receipt == nil || receipt.ChannelID != okRow.ID {
		t.Fatalf("Send webhook 500 = (%v, %v), want (ChannelID=%d, err)", receipt, err, okRow.ID)
	}

	// wrapSendFailure branches
	blockedErr := fmt.Errorf("%w: %w", notify.ErrNotConfigured, notify.ErrBlockedTarget)
	wrapped := s.wrapSendFailure(1, blockedErr)
	if !errors.Is(wrapped, ErrChannelNotConfigured) || !strings.Contains(wrapped.Error(), EnvAllowPrivateWebhook) {
		t.Fatalf("wrapSendFailure blocked = %v, expected ErrChannelNotConfigured + env hint", wrapped)
	}
	plain := s.wrapSendFailure(1, errors.New("status 500"))
	if plain == nil || errors.Is(plain, ErrChannelNotConfigured) {
		t.Fatalf("wrapSendFailure plain = %v", plain)
	}
}

func TestSettingsSenderAndHelpers(t *testing.T) {
	// Schema lookup & list helpers
	schemas := ListSettingsSchemas()
	if len(schemas) == 0 {
		t.Fatal("ListSettingsSchemas returned empty")
	}
	if !IsSettingsType("TELEGRAM") {
		t.Fatal("TELEGRAM should be a settings type")
	}
	if IsSettingsType("NOT_EXIST") {
		t.Fatal("NOT_EXIST should not be a settings type")
	}
	if SettingsSchemaByType("NOT_EXIST") != nil {
		t.Fatal("unknown schema should be nil")
	}
	if _, err := BuildSettingsService("TELEGRAM", nil); err != nil {
		t.Fatalf("BuildSettingsService with nil settings failed: %v", err)
	}

	// settingsMap helpers
	var nilMap settingsMap
	if nilMap.str("a") != "" || nilMap.int("a") != 0 || nilMap.int64("a") != 0 || nilMap.strSlice("a") != nil {
		t.Fatal("nil settingsMap helpers should return zero values")
	}
	m := settingsMap{
		"s":     "  hi ",
		"f":     float64(42),
		"nstr":  "99",
		"bool":  true,
		"csv":   "a, b, , c",
		"slice": []any{"x", 123, "", "y"},
	}
	if m.str("s") != "hi" || m.str("f") != "42" || m.str("bool") != "" {
		t.Fatalf("str helper mismatch")
	}
	if m.int("f") != 42 || m.int("nstr") != 99 || m.int("bool") != 0 {
		t.Fatalf("int helper mismatch")
	}
	if m.int64("f") != 42 || m.int64("nstr") != 99 || m.int64("bool") != 0 {
		t.Fatalf("int64 helper mismatch")
	}
	if got := strings.Join(m.strSlice("csv"), "|"); got != "a|b|c" {
		t.Fatalf("strSlice(csv) = %q, want a|b|c", got)
	}
	if got := strings.Join(m.strSlice("slice"), "|"); got != "x|y" {
		t.Fatalf("strSlice(slice) = %q, want x|y", got)
	}
	if m.strSlice("bool") != nil {
		t.Fatal("strSlice(bool) should be nil")
	}

	// SettingsAccount target helpers
	unknownAcc := &SettingsAccount{TypeName: "NOT_EXIST"}
	if unknownAcc.needsTarget() {
		t.Fatal("unknown account needsTarget should be false")
	}
	if unknownAcc.targetLabel() != "target" {
		t.Fatalf("unknown account targetLabel = %q, want target", unknownAcc.targetLabel())
	}
	if err := validateSettingsRequired(unknownAcc); err == nil {
		t.Fatal("validateSettingsRequired unknown type should fail")
	}

	// SettingsSender with ent sqlite + httptest
	env := newChannelTestEnv(t)
	s := NewSettingsSender(env.repo)
	if s.Channel() != notifyV1.Channel_EXT {
		t.Fatalf("Channel() = %v, want EXT", s.Channel())
	}

	if _, err := s.Send(env.ctx, nil); err == nil {
		t.Fatal("nil req should fail")
	}
	if err := s.Precheck(env.ctx, 0); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(0) = %v, want ErrChannelNotConfigured", err)
	}
	if _, err := s.Send(env.ctx, &SendRequest{Title: "t"}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Send(0) = %v, want ErrChannelNotConfigured", err)
	}
	if err := s.Precheck(env.ctx, 99999); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck(99999) = %v, want ErrChannelNotConfigured", err)
	}

	// Non-EXT channel rejected
	emailRow := env.client.NotificationChannel.Create().
		SetName("email").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, emailRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck non-EXT = %v, want ErrChannelNotConfigured", err)
	}

	// Disabled EXT channel rejected
	offRow := env.client.NotificationChannel.Create().
		SetName("tg-off").
		SetType(notificationchannel.TypeTelegram).
		SetStatus(notificationchannel.StatusOff).
		SetSettings(`{"botToken":"123:ABC"}`).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, offRow.ID); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Precheck disabled EXT = %v, want ErrChannelNotConfigured", err)
	}

	// Enabled TELEGRAM channel backed by httptest server
	var status int32 = http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(int(atomic.LoadInt32(&status)))
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":99}}`))
	}))
	defer srv.Close()

	tgRow := env.client.NotificationChannel.Create().
		SetName("tg-on").
		SetType(notificationchannel.TypeTelegram).
		SetStatus(notificationchannel.StatusOn).
		SetSettings(fmt.Sprintf(`{"botToken":"123:ABC","apiBase":%q}`, srv.URL)).
		SaveX(env.ctx)
	if err := s.Precheck(env.ctx, tgRow.ID); err != nil {
		t.Fatalf("Precheck valid EXT = %v, want nil", err)
	}

	// Missing required target
	if _, err := s.Send(env.ctx, &SendRequest{ChannelID: tgRow.ID, Title: "t"}); !errors.Is(err, ErrChannelNotConfigured) {
		t.Fatalf("Send missing target = %v, want ErrChannelNotConfigured", err)
	}

	// Successful explicit send
	receipt, err := s.Send(env.ctx, &SendRequest{
		ChannelID: tgRow.ID,
		Target:    "123456",
		Title:     "Hello",
		Content:   "World",
	})
	if err != nil || receipt == nil || receipt.ChannelID != tgRow.ID {
		t.Fatalf("Send EXT ok = (%v, %v), want (ChannelID=%d, nil)", receipt, err, tgRow.ID)
	}

	// Self-pick (channelID=0)
	receipt, err = s.Send(env.ctx, &SendRequest{
		Target:  "123456",
		Title:   "Hello",
		Content: "Self-pick",
	})
	if err != nil || receipt == nil {
		t.Fatalf("Send EXT self-pick = (%v, %v), want (non-nil, nil)", receipt, err)
	}

	// Remote 500 error returns receipt with ChannelID
	atomic.StoreInt32(&status, http.StatusInternalServerError)
	receipt, err = s.Send(env.ctx, &SendRequest{
		ChannelID: tgRow.ID,
		Target:    "123456",
		Title:     "Fail",
		Content:   "Body",
	})
	if err == nil || receipt == nil || receipt.ChannelID != tgRow.ID {
		t.Fatalf("Send EXT 500 = (%v, %v), want (ChannelID=%d, err)", receipt, err, tgRow.ID)
	}
}

func TestSettingsCryptoEdgeCases(t *testing.T) {
	if _, err := NormalizeSettingsForStore("UNKNOWN", `{}`); err == nil {
		t.Fatal("unknown type should fail")
	}
	if _, err := NormalizeSettingsForStore("TELEGRAM", ""); err == nil {
		t.Fatal("empty json should fail")
	}

	if _, err := MergeSettingsForStore("UNKNOWN", `{}`, `{}`); err == nil {
		t.Fatal("unknown type should fail")
	}
	if _, err := MergeSettingsForStore("TELEGRAM", `{}`, ""); err == nil {
		t.Fatal("empty json should fail")
	}
	if _, err := MergeSettingsForStore("TELEGRAM", `{}`, "not-json"); err == nil {
		t.Fatal("invalid json should fail")
	}
	if _, err := MergeSettingsForStore("TELEGRAM", "", `{"botToken":""}`); err == nil {
		t.Fatal("missing required sensitive field with empty old should fail")
	}
	if _, err := MergeSettingsForStore("TELEGRAM", "broken-json", `{"botToken":"new-tok"}`); err != nil {
		t.Fatalf("broken old json should fall back to incoming, got %v", err)
	}

	if m, err := DecryptSettings("TELEGRAM", ""); err != nil || len(m) != 0 {
		t.Fatalf("empty decrypt = (%v, %v)", m, err)
	}
	if _, err := DecryptSettings("TELEGRAM", "not-json"); err == nil {
		t.Fatal("invalid json decrypt should fail")
	}
	if _, err := DecryptSettings("UNKNOWN", `{}`); err == nil {
		t.Fatal("unknown type decrypt should fail")
	}

	if got := SanitizeSettingsForDTO("TELEGRAM", ""); got != "" {
		t.Fatalf("empty sanitize = %q", got)
	}
	if got := SanitizeSettingsForDTO("TELEGRAM", "not-json"); got != "" {
		t.Fatalf("invalid json sanitize = %q", got)
	}
	if got := SanitizeSettingsForDTO("UNKNOWN", `{"a":"b"}`); got != `{"a":"b"}` {
		t.Fatalf("unknown type sanitize = %q", got)
	}
}
