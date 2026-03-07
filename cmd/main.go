package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/config"
	"github.com/yggfiesta/yggfiesta/internal/ui"
	"github.com/yggfiesta/yggfiesta/internal/yggmail"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Msg("Starting YggFiesta...")

	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Warn().Err(err).Msg("Failed to load config, using defaults")
		cfg = &config.Config{
			Yggdrasil: config.YggdrasilConfig{
				Peer: "tls://yggpeer.tilde.green:59454",
			},
			Yggmail: config.YggmailConfig{
				IMAPPort: 1143,
				SMTPPort: 1025,
				Database: "./yggfiesta.db",
				Password: "watermelon",
			},
		}
	}

	manager := yggmail.NewManager(cfg)
	if err := manager.Start(); err != nil {
		log.Error().Err(err).Msg("Failed to start yggmail")
		fmt.Fprintf(os.Stderr, "Failed to start yggmail: %v\n", err)
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info().Msg("Shutting down...")
		manager.Stop()
		os.Exit(0)
	}()

	app := ui.NewApp(cfg)
	if err := app.Start(); err != nil {
		log.Error().Err(err).Msg("Application error")
	}

	manager.Stop()
	log.Info().Msg("YggFiesta stopped")
}
