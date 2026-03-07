package yggmail

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/yggfiesta/yggfiesta/internal/config"
)

type Manager struct {
	cmd    *exec.Cmd
	cfg    *config.Config
	done   chan struct{}
	ctx    context.Context
	cancel context.CancelFunc
}

func NewManager(cfg *config.Config) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		cfg:    cfg,
		done:   make(chan struct{}),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (m *Manager) Start() error {
	log.Info().Msg("Starting yggmail...")

	yggmailPath, err := m.findYggmail()
	if err != nil {
		return err
	}

	args := []string{
		"-peer", m.cfg.Yggdrasil.Peer,
		"-database", m.cfg.Yggmail.Database,
		"-password", m.cfg.Yggmail.Password,
		"-smtp", fmt.Sprintf("localhost:%d", m.cfg.Yggmail.SMTPPort),
		"-imap", fmt.Sprintf("localhost:%d", m.cfg.Yggmail.IMAPPort),
	}

	log.Debug().Str("path", yggmailPath).Strs("args", args).Msg("Spawning yggmail")

	m.cmd = exec.CommandContext(m.ctx, yggmailPath, args...)
	m.cmd.Stdout = os.Stdout
	m.cmd.Stderr = os.Stderr
	m.cmd.Stdin = os.Stdin

	if err := m.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start yggmail: %w", err)
	}

	if err := m.waitForPorts(); err != nil {
		m.Stop()
		return err
	}

	log.Info().Msg("yggmail started successfully")
	close(m.done)
	return nil
}

func (m *Manager) findYggmail() (string, error) {
	paths := []string{
		"./assets/yggmail",
		filepath.Join(os.Getenv("HOME"), ".yggfiesta", "yggmail"),
		"/usr/local/bin/yggmail",
		"/usr/bin/yggmail",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			log.Debug().Str("path", path).Msg("Found yggmail binary")
			if err := os.Chmod(path, 0755); err != nil {
				log.Warn().Err(err).Str("path", path).Msg("Failed to chmod yggmail")
			}
			return path, nil
		}
	}

	return "", fmt.Errorf("yggmail binary not found in any of: %v", paths)
}

func (m *Manager) waitForPorts() error {
	maxWait := 30 * time.Second
	checkInterval := 500 * time.Millisecond
	start := time.Now()

	imapAddr := fmt.Sprintf("localhost:%d", m.cfg.Yggmail.IMAPPort)
	smtpAddr := fmt.Sprintf("localhost:%d", m.cfg.Yggmail.SMTPPort)

	for {
		if time.Since(start) > maxWait {
			return fmt.Errorf("timeout waiting for IMAP/SMTP ports after %v", maxWait)
		}

		imapReady, _ := m.checkPort(imapAddr)
		smtpReady, _ := m.checkPort(smtpAddr)

		if imapReady && smtpReady {
			log.Debug().Msg("Both IMAP and SMTP ports are ready")
			return nil
		}

		if m.cmd.ProcessState != nil && m.cmd.ProcessState.Exited() {
			return fmt.Errorf("yggmail process exited unexpectedly")
		}

		log.Debug().Bool("imap", imapReady).Bool("smtp", smtpReady).Msg("Waiting for ports...")
		time.Sleep(checkInterval)
	}
}

func (m *Manager) checkPort(addr string) (bool, error) {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return false, err
	}
	conn.Close()
	return true, nil
}

func (m *Manager) Stop() error {
	log.Info().Msg("Stopping yggmail...")
	m.cancel()

	if m.cmd != nil && m.cmd.Process != nil {
		if err := m.cmd.Process.Kill(); err != nil {
			log.Warn().Err(err).Msg("Failed to kill yggmail process")
		}
		m.cmd.Wait()
	}

	log.Info().Msg("yggmail stopped")
	return nil
}
