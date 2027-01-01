package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-shop/pkg/logx"
)

func TestLoadConfigAndConfigured(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_PORT", "")
	t.Setenv("SMTP_USER", "")
	t.Setenv("SMTP_PASS", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("SMTP_FROM_NAME", "")

	cfg := LoadConfig()
	assert.Equal(t, 587, cfg.Port)
	assert.Equal(t, defaultFromName, cfg.FromName)
	assert.False(t, cfg.Configured())

	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "465")
	t.Setenv("SMTP_USER", "user@example.com")
	t.Setenv("SMTP_PASS", "pw")
	cfg = LoadConfig()
	assert.Equal(t, 465, cfg.Port)
	assert.Equal(t, "user@example.com", cfg.From)
	assert.True(t, cfg.Configured())
}

func TestSenderDegradedAndHelpers(t *testing.T) {
	logger := logx.NewFromLogger(bLogger.NewStdLogger())
	s := NewSender(Config{}, logger)
	assert.False(t, s.IsConfigured())
	assert.NoError(t, s.Send("to@example.com", "subject", "body"))

	assert.Equal(t, "SSL", tlsModeOf(465))
	assert.Equal(t, "START_TLS", tlsModeOf(587))
	assert.Equal(t, "START_TLS", tlsModeOf(25))

	assert.Equal(t, "a***@example.com", MaskEmail("alice@example.com"))
	assert.Equal(t, "a***@example.com", MaskEmail("a@example.com"))
	assert.Equal(t, "invalid", MaskEmail("invalid"))
	assert.Equal(t, "@example.com", MaskEmail("@example.com"))
	assert.Equal(t, "alice@", MaskEmail("alice@"))
}
