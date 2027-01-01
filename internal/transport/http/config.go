package http

// Config holds HTTP server settings for WalletBase.
type Config struct {
	Port string
}

// DefaultConfig returns the default HTTP server configuration.
func DefaultConfig() Config {
	return Config{
		Port: "8081",
	}
}
