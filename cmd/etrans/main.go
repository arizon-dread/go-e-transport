package main

import (
	"fmt"
	"log"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/DeRuina/timberjack"
	"github.com/arizon-dread/go-e-transport/pkg/config"
	"github.com/arizon-dread/go-e-transport/pkg/monitor"
)

func init() {
	config.InitConfig()
}

func main() {
	log.Println("starting etrans")
	rotator := createLogger()

	// start file monitor
	m := monitor.New()
	defer func() {
		m.Cancel()
		err := rotator.Close()
		if err != nil {
			fmt.Printf("Failed closing the log rotator, %v", err)
		}
	}()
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
