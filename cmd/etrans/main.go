package main

import (
	"log"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/DeRuina/timberjack"
	"github.com/arizon-dread/go-e-transport/pkg/config"
)

func main() {
	cfg := config.GetConfig()
	rotator := createLogger()
	defer rotator.Close()

	// start file monitor
	// start consumer for each product type and counterpart
	ch := make(chan string)
	if cfg.ContinuousMonitoring {
		select {
		case v, ok := <-ch:
			if ok {
				log.Printf("%v", v)
				// got something to send, perform send action.
			}
		}
	}
	// start file monitor under outbox
	// send folder to worker
}

func init() {
	config.LoadConfig()
}

func createLogger() *timberjack.Logger {
	cfg := config.GetConfig()
	logDir := "./log"
	for k, v := range cfg.FolderPaths {
		if strings.EqualFold(k, "log") {
			logDir = v
		}
	}
	rotator := &timberjack.Logger{
		Filename:   filepath.Join(logDir, "etrans.log"),
		RotateAt:   []string{"00:00"},
		LocalTime:  true,
		MaxSize:    100, // MB
		MaxBackups: 100,
		MaxAge:     90, // days
	}
	logger := slog.New(slog.NewTextHandler(rotator, nil))
	slog.SetDefault(logger)
	return rotator
}
