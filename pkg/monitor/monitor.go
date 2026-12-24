package monitor

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/arizon-dread/go-e-transport/models"
	"github.com/arizon-dread/go-e-transport/pkg/config"
	"github.com/arizon-dread/go-e-transport/pkg/dirlister"
	"github.com/fsnotify/fsnotify"
)

type Monitor struct {
	rcpts        []models.Recipient
	sendFolders  []*folderWatcher
	rcptWatchers []*rcptWatcher
	Cancel       context.CancelFunc
	// Nuke         chan struct{}
}

type rcptWatcher struct {
	Name    string
	Watcher *fsnotify.Watcher
	Done    chan struct{}
}
type folderWatcher struct {
	Watcher *fsnotify.Watcher
	Path    string
	Done    chan struct{}
}

func (m *Monitor) AddRcpt(rcpt models.Recipient) {
	m.rcpts = append(m.rcpts, rcpt)
	path := filepath.Join(config.GetOutbox(), rcpt.Name)
	m.addRcptWatcher(rcpt.Name, path)
}

func (m *Monitor) DeleteRcpt(rcpt models.Recipient) {
	for i, rcptW := range m.rcptWatchers {
		if rcptW.Name == rcpt.Name {
			<-rcptW.Done
			m.rcptWatchers = append(m.rcptWatchers[:i], m.rcptWatchers[i+1:]...)
			break
		}
	}
}

func (m *Monitor) addRcptWatcher(name string, path string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatalf("unable to start filewatcher, %v", err)
	}
	err = watcher.Add(path)
	if err != nil {
		log.Printf("unable to add watcher for recipient %v, err: %v", name, err)
	} else {
		done := make(chan (struct{}))
		m.rcptWatchers = append(m.rcptWatchers, &rcptWatcher{
			Name:    name,
			Watcher: watcher,
			Done:    done,
		})
	}
}

func (m *Monitor) AddSendFolder(path string) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("unable to create new watcher for %v, err: %v", path, err)
	}
	err = w.Add(path)
	if err != nil {
		log.Printf("unable to create new watcher when adding path %v, err: %v", path, err)
	} else {
		fw := &folderWatcher{
			Watcher: w,
			Path:    path,
			Done:    make(chan (struct{})),
		}
		m.sendFolders = append(m.sendFolders, fw)
	}
}

func New() *Monitor {
	cfg := config.GetConfig()

	ctx, cancel := context.WithCancel(context.Background())
	m := &Monitor{
		rcpts:  cfg.Recipients,
		Cancel: cancel,
	}
	p := config.GetOutbox()
	subdirs, isLeaf, err := dirlister.FindSubDirs(p)
	if err != nil {
		log.Fatalf("unable to list subdirs in outbox, %v", err)
	}
	if isLeaf {
		log.Println("there doesn't seem to be any recipients/products folders in outbox.")
	}
	var nonContractedDirs []os.DirEntry
	for _, d := range subdirs {
		found := false
		for _, r := range m.rcpts {
			if strings.EqualFold(d.Name(), r.Name) {
				found = true
				// append
				m.addRcptWatcher(r.Name, filepath.Join(p, d.Name()))
			}
		}
		if !found {
			nonContractedDirs = append(nonContractedDirs, d)
		}
	}
	if len(nonContractedDirs) > 0 {
		invalidFolders := "Detected folders that doesn't have corresponding config:"
		for _, f := range nonContractedDirs {
			invalidFolders = fmt.Sprintf("%s %s,", invalidFolders, f.Name())
		}
		invalidFolders = strings.TrimSuffix(invalidFolders, ",")
		log.Println(invalidFolders)
	}
	for _, rw := range m.rcptWatchers {
		go MonitorRcpt(rw, ctx)
	}
	for _, sf := range m.sendFolders {
		go MonitorSendFolder(sf, ctx)
	}
	return m
}
