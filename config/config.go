package config

import "time"

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Auth     AuthConfig     `yaml:"auth"`
	MCP      MCPConfig      `yaml:"mcp"`
	Log      LogConfig      `yaml:"log"`
}

type ServerConfig struct {
	Address         string `yaml:"address"`
	InternalAddress string `yaml:"internal_address"`
	// PublicURL is the externally-reachable base URL (scheme + host, no
	// trailing slash). Used as the OAuth issuer, the RFC 8707 resource
	// indicator audience, and to build discovery document URLs.
	PublicURL       string        `yaml:"public_url"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type AuthConfig struct {
	// JWTPrivateKey is the PKCS#8 PEM ES256 signing key (set ${JWT_PRIVATE_KEY}).
	JWTPrivateKey    string        `yaml:"jwt_private_key"`
	AccessTokenTTL   time.Duration `yaml:"access_token_ttl"`
	RefreshTokenTTL  time.Duration `yaml:"refresh_token_ttl"`
	RegistrationOpen bool          `yaml:"registration_open"`
	CookieDomain     string        `yaml:"cookie_domain"`
	CookieSecure     bool          `yaml:"cookie_secure"`
}

// MCPConfig configures the Model Context Protocol surface.
type MCPConfig struct {
	Enabled        bool          `yaml:"enabled"`
	AccessTokenTTL time.Duration `yaml:"access_token_ttl"`
	CodeTTL        time.Duration `yaml:"code_ttl"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func defaults() Config {
	return Config{
		Server: ServerConfig{
			Address:         ":8080",
			InternalAddress: ":9090",
			ReadTimeout:     15 * time.Second,
			WriteTimeout:    30 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		Database: DatabaseConfig{
			Path: "./data/training.db",
		},
		Auth: AuthConfig{
			AccessTokenTTL:   15 * time.Minute,
			RefreshTokenTTL:  720 * time.Hour,
			RegistrationOpen: false,
			CookieSecure:     true,
		},
		MCP: MCPConfig{
			Enabled:        true,
			AccessTokenTTL: 15 * time.Minute,
			CodeTTL:        60 * time.Second,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
	}
}
