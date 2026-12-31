package config

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Postgres       PostgresConfig
	JWT            JWTConfig
	RefreshSession RefreshSessionConfig
	HTTP           HTTPConfig
	S3             S3Config
	Files          FileConfig
}

type PostgresConfig struct {
	Host            string        `env:"DB_HOST" validate:"required"`
	Port            int           `env:"DB_PORT" validate:"required,gte=1,lte=65535"`
	User            string        `env:"DB_USER" validate:"required"`
	Password        string        `env:"DB_PASS" validate:"required"`
	Database        string        `env:"DB_NAME" validate:"required"`
	SSLMode         string        `env:"DB_SSLMODE" validate:"required,oneof=disable allow prefer require verify-ca verify-full"`
	MaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS" validate:"gt=0"`
	ConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME" validate:"gt=0"`
	ConnMaxIdleTime time.Duration `env:"DB_CONN_MAX_IDLE_TIME" validate:"gt=0"`
}

type S3Config struct {
	Region                string `env:"S3_REGION" validate:"required"`
	Endpoint              string `env:"S3_ENDPOINT" validate:"required"`
	AccessKeyID           string `env:"S3_ACCESS_KEY_ID" validate:"required"`
	SecretAccessKey       string `env:"S3_ACCESS_KEY" validate:"required"`
	CheckBucketsOnStartup bool   `env:"S3_CHECK_BUCKETS_ON_STARTUP" env-default:"true"`
	S3Buckets
}

type S3Buckets struct {
	AvatarsName string `env:"S3_AVATARS_BUCKET" validate:"required"`
	AvatarsURL  string `env:"S3_AVATARS_DOMAIN" validate:"required,http_url"`
	PublicName  string `env:"S3_PUBLIC_BUCKET"`
	PublicURL   string `env:"S3_PUBLIC_DOMAIN" validate:"omitempty,http_url"`
	PrivateName string `env:"S3_PRIVATE_BUCKET"`
}

type FileConfig struct {
	UploadTTL   time.Duration `env:"FILES_UPLOAD_TTL" env-default:"10m" validate:"gt=0"`
	IOTimeout   time.Duration `env:"FILES_IO_TIMEOUT" env-default:"30s" validate:"gt=0"`
	DownloadTTL time.Duration `env:"FILES_DOWNLOAD_TTL" env-default:"5m" validate:"gt=0"`
}

type JWTConfig struct {
	Key      []byte        `env:"JWT_KEY" validate:"required"`
	Issuer   string        `env:"JWT_ISSUER" validate:"required"`
	Audience string        `env:"JWT_AUDIENCE" validate:"required"`
	TTL      time.Duration `env:"JWT_TTL" validate:"gt=0"`
}

type RefreshSessionConfig struct {
	TTL time.Duration `env:"REFRESH_TTL" validate:"gt=0"`
}

type HTTPConfig struct {
	CookieSecure            bool     `env:"COOKIE_SECURE"`
	WebSocketAllowedOrigins []string `env:"WS_ALLOWED_ORIGINS" env-separator:"," validate:"omitempty,dive,http_url"`

	Rate  float64 `env:"RATE" validate:"required,gt=0"`
	Burst int     `env:"BURST" validate:"required,gt=0"`

	LoginRatePerMinute float64 `env:"LOGIN_RATE_PER_MINUTE" validate:"gt=0"`
	LoginBurst         int     `env:"LOGIN_BURST" validate:"gt=0"`

	RegisterRatePerMinute float64 `env:"REGISTER_RATE_PER_MINUTE" validate:"gt=0"`
	RegisterBurst         int     `env:"REGISTER_BURST" validate:"gt=0"`
}

func Load() (*Config, error) {
	var cfg Config

	err := cleanenv.ReadEnv(&cfg)
	if err != nil {
		return nil, fmt.Errorf("read env: %w", err)
	}

	err = validateConfig(&cfg)
	if err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func validateConfig(cfg *Config) error {
	v := validator.New(validator.WithRequiredStructEnabled())

	v.RegisterStructValidation(validateJWTConfig, JWTConfig{})

	err := v.Struct(cfg)
	if err != nil {
		return err
	}
	if cfg.S3.PublicName != "" && cfg.S3.PublicName == cfg.S3.PrivateName {
		return fmt.Errorf("public and private file buckets must be different")
	}
	if cfg.S3.PrivateName != "" && cfg.S3.PrivateName == cfg.S3.AvatarsName {
		return fmt.Errorf("private files and public avatars must use different buckets")
	}
	if (cfg.S3.PublicName == "") != (cfg.S3.PublicURL == "") {
		return fmt.Errorf("S3_PUBLIC_BUCKET and S3_PUBLIC_DOMAIN must be configured together")
	}

	return nil
}

func validateJWTConfig(sl validator.StructLevel) {
	cfg := sl.Current().Interface().(JWTConfig)

	if len(cfg.Key) < 32 {
		sl.ReportError(
			cfg.Key,
			"Key",
			"Key",
			"minbytes",
			"32",
		)
	}
}
