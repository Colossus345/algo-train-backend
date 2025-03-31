package config

type Config struct {
	KafkaBrokers []string
	KafkaTopic   string
}

func LoadConfig() *Config {
	// In a real app, load from environment variables
	return &Config{
		KafkaBrokers: []string{"localhost:9092"},
		KafkaTopic:   "code-submissions",
	}
}
