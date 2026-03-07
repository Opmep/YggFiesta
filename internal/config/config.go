package config

import (
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

type Config struct {
	Yggdrasil YggdrasilConfig `mapstructure:"yggdrasil"`
	Yggmail   YggmailConfig   `mapstructure:"yggmail"`
}

type YggdrasilConfig struct {
	Peer string `mapstructure:"peer"`
}

type YggmailConfig struct {
	IMAPPort int    `mapstructure:"imap_port"`
	SMTPPort int    `mapstructure:"smtp_port"`
	Database string `mapstructure:"database"`
	Password string `mapstructure:"password"`
}

func Load(path string) (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath(os.Getenv("HOME") + "/.yggfiesta")

	viper.SetDefault("yggdrasil.peer", "tls://yggpeer.tilde.green:59454")
	viper.SetDefault("yggmail.imap_port", 1143)
	viper.SetDefault("yggmail.smtp_port", 1025)
	viper.SetDefault("yggmail.database", "./yggfiesta.db")
	viper.SetDefault("yggmail.password", "watermelon")

	if path != "" {
		viper.SetConfigFile(path)
	}

	if err := viper.ReadInConfig(); err != nil {
		log.Debug().Err(err).Msg("No config file found, using defaults")
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Save(path string) error {
	viper.Set("yggdrasil.peer", c.Yggdrasil.Peer)
	viper.Set("yggmail.imap_port", c.Yggmail.IMAPPort)
	viper.Set("yggmail.smtp_port", c.Yggmail.SMTPPort)
	viper.Set("yggmail.database", c.Yggmail.Database)
	viper.Set("yggmail.password", c.Yggmail.Password)

	if path == "" {
		path = "config.yaml"
	}

	if err := viper.WriteConfigAs(path); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func (c *Config) IMAPAddress() string {
	return fmt.Sprintf("localhost:%d", c.Yggmail.IMAPPort)
}

func (c *Config) SMTPAddress() string {
	return fmt.Sprintf("localhost:%d", c.Yggmail.SMTPPort)
}
