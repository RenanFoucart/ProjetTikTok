package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config holds all runtime configuration knobs for the CLI workflow.
type Config struct {
	PostgresURL string
	RedisURL    string
	S3Endpoint  string
	S3Bucket    string
	FFmpegPath  string
	YtDlpPath   string
	TikTokAuth  string

	DefaultCategory string
	ReviewUser      string
}

// Load loads configuration from environment variables and optional config files.
func Load() (*Config, error) {
	v := viper.New()
	return LoadWith(v)
}

// LoadWith allows callers (like Cobra) to provide their preconfigured viper instance.
func LoadWith(v *viper.Viper) (*Config, error) {
	configureViper(v)

	if err := bindDefaults(v); err != nil {
		return nil, err
	}

	cfg := &Config{
		PostgresURL:     v.GetString("postgres_url"),
		RedisURL:        v.GetString("redis_url"),
		S3Endpoint:      v.GetString("s3_endpoint"),
		S3Bucket:        v.GetString("s3_bucket"),
		FFmpegPath:      v.GetString("ffmpeg_path"),
		YtDlpPath:       v.GetString("ytdlp_path"),
		TikTokAuth:      v.GetString("tiktok_auth"),
		DefaultCategory: v.GetString("default_category"),
		ReviewUser:      v.GetString("review_user"),
	}

	return cfg, nil
}

func bindDefaults(v *viper.Viper) error {
	// Placeholder for reading config file later.
	return nil
}

func configureViper(v *viper.Viper) {
	v.SetEnvPrefix("tiktokbot")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("postgres_url", "postgres://localhost:5432/projettiktok?sslmode=disable")
	v.SetDefault("ffmpeg_path", "ffmpeg")
	v.SetDefault("ytdlp_path", "yt-dlp")
	v.SetDefault("default_category", "general")
}
