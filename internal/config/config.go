package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime configuration for ctxproxy.
type Config struct {
	ListenAddr         string
	AnthropicUpstream  string
	OpenAIUpstream     string
	RecentTurnsToKeep  int
	MinDedupTokens     int
	MinTrimTokens      int
	SummarizeThreshold int
	SummarizerURL      string
	SummarizerModel    string
	EnablePromptCache  bool
	Verbose            bool
	SessionTTL         time.Duration // idle sessions are pruned after this
	MaxSessions        int           // soft cap; oldest pruned when exceeded
	MaxBodyBytes       int64         // maximum request body size in bytes
}

// LoadFromEnv returns a Config populated from environment variables with sensible defaults.
func LoadFromEnv() Config {
	return Config{
		ListenAddr:         getEnv("CTXPROXY_ADDR", "127.0.0.1:8080"),
		AnthropicUpstream:  getEnv("ANTHROPIC_UPSTREAM", "https://api.anthropic.com"),
		OpenAIUpstream:     getEnv("OPENAI_UPSTREAM", "https://api.openai.com"),
		RecentTurnsToKeep:  getEnvInt("CTXPROXY_RECENT_TURNS", 4),
		MinDedupTokens:     getEnvInt("CTXPROXY_MIN_DEDUP_TOKENS", 120),
		MinTrimTokens:      getEnvInt("CTXPROXY_MIN_TRIM_TOKENS", 350),
		SummarizeThreshold: getEnvInt("CTXPROXY_SUMMARIZE_THRESHOLD", 60000),
		SummarizerURL:      getEnv("CTXPROXY_SUMMARIZER_URL", ""),
		SummarizerModel:    getEnv("CTXPROXY_SUMMARIZER_MODEL", "claude-3-5-haiku-latest"),
		EnablePromptCache:  getEnvBool("CTXPROXY_ENABLE_CACHE", true),
		Verbose:            getEnvBool("CTXPROXY_VERBOSE", false),
		SessionTTL:         getEnvDuration("CTXPROXY_SESSION_TTL", 2*time.Hour),
		MaxSessions:        getEnvInt("CTXPROXY_MAX_SESSIONS", 5000),
		MaxBodyBytes:       getEnvInt64("CTXPROXY_MAX_BODY_BYTES", 32*1024*1024),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
