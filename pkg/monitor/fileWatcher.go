package monitor

import (
	"log"

	"github.com/fsnotify/fsnotify"
)

func MonitorRcpt(rcptWatcher *rcptWatcher) {
	select {
	case event, ok := <-rcptWatcher.Watcher.Events:
		if !ok {
			log.Printf("got non-ok event from rcptWatcher %v", rcptWatcher.Name)
			return
		}
		if event.Has(fsnotify.Create) {
			// check if the new folder is a valid product type, if so, add the new folder to sendFolders and make sure a new monitor is wired up.
		}
	case <-rcptWatcher.Done:
		log.Printf("rcptWatcher %v was instructed to shut down, stopping file watcher and closing channel", rcptWatcher.Name)
		// remove rcptWatcher from *Monitor in calling func (unless we're shutting down)
		rcptWatcher.Watcher.Close()
		close(rcptWatcher.Done)
		return
	}
}

func MonitorSendFolder() {
}
