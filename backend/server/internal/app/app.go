package app

import (
	"gorm.io/gorm"

	"app.local/server/internal/capabilities/realtime"
	"app.local/server/internal/capabilities/workflow/durable"
	"app.local/server/internal/domain"
	"app.local/server/internal/infra/config"
	"app.local/server/internal/infra/email"
	"app.local/server/internal/infra/events"
	"app.local/server/internal/infra/migration"
	"app.local/server/internal/infra/ratelimit"
	"app.local/server/internal/starter"
)

// Application holds all application dependencies injected via Wire.
// This is the root container for the entire application.
type Application struct {
	Config          *config.Config
	DB              *gorm.DB
	EmailService    *email.Service
	EventBus        *events.EventBus
	Migrator        *migration.Migrator
	RateLimitStores *ratelimit.Stores
	// Workflows is the durable workflow engine; nil when the database is disabled.
	Workflows *durable.Engine
	// Realtime carries change hints to open event streams. The HTTP server shuts it down.
	Realtime               realtime.Broker
	Starters               *starter.Registry
	AuditRecorder          domain.AuditLogRecorder
	AuditMaintainer        domain.AuditLogMaintainer
	AuthenticationSessions domain.AuthenticationSessionMaintainer
	NotificationPublisher  domain.NotificationPublisher
	NotificationDispatcher domain.NotificationDispatcher
	AssetReader            domain.AssetReader
	AssetMaintainer        domain.AssetMaintainer
	SettingReader          domain.SettingReader
	AppSettingWriter       domain.AppSettingWriter
	UsageReader            domain.UsageReader
	UsageRecorder          domain.UsageRecorder
	UsageConsumer          domain.UsageConsumer
	UsageQuotaWriter       domain.UsageQuotaWriter
	UsageMaintainer        domain.UsageMaintainer
	WebhookPublisher       domain.WebhookPublisher
	WebhookDispatcher      domain.WebhookDispatcher
	WebhookTester          domain.WebhookTester
	WebhookMaintainer      domain.WebhookMaintainer
	OperatorGrants         domain.OperatorGrantStore
	// MFASecretReencrypter and WebhookSecretReencrypter move stored ciphertexts to the current
	// encryption key after a key rotation.
	MFASecretReencrypter     domain.MFASecretReencrypter
	WebhookSecretReencrypter domain.WebhookSecretReencrypter
}
