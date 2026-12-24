package monitor

import (
	"context"
	"fmt"
	"log"

	"github.com/arizon-dread/go-e-transport/pkg/dirlister"
	"github.com/arizon-dread/go-e-transport/pkg/sender"
	"github.com/fsnotify/fsnotify"
)

func MonitorRcpt(rcptWatcher *rcptWatcher, ctx context.Context) {
	select {
	case <-ctx.Done():
		log.Printf("recipient watcher %v was cancelled by context", rcptWatcher.Name)
		rcptWatcher.Watcher.Close()
		close(rcptWatcher.Done)
		return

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

//func FindLeaves(path string, d fs.DirEntry, err error) error {
//	if err != nil {
//		log.Printf("couldn't access %s: %v", path, err)
//		return err
//	}
//	if d.IsDir() {
//		return nil // not leaf, keep walking
//	}
//	//It's a file. Handle the file.
//	return nil
//}

func MonitorSendFolder(folderWatcher *folderWatcher, ctx context.Context) {
	select {
	case <-ctx.Done():
		log.Println("folderwatcher was cancelled by context")
		folderWatcher.Watcher.Close()
		close(folderWatcher.Done)
		return
	case event, ok := <-folderWatcher.Watcher.Events:
		if !ok {
			log.Printf("folderWatcher for path %v received a non-ok event", folderWatcher.Path)
			return
		}
		if event.Has(fsnotify.Create) {

			subdirs, isLeaf, err := dirlister.FindSubDirs(event.Name)
			if err != nil {
				log.Printf("got err when trying to get content of newly created file/folder, %v", err)
			}
			dirContents := ""
			for _, d := range subdirs {
				dirContents = fmt.Sprintf("%s, %s", dirContents, d.Name())
			}
			log.Printf("found files: %v", dirContents)
			if isLeaf {
				log.Printf("it's a leaf")
				req, path, err := sender.GetReq(event.Name)
				if err != nil {
					log.Printf("error creating request form path %, error: %v", path, err)
					return
				}
				err = sender.Send(req, event.Name, path)
				if err != nil {
					log.Printf("error sending message to recipient, %v", err)
				} else {
					log.Printf("message sent %v", event.Name)
				}
			}
		}
	case <-folderWatcher.Done:
		log.Printf("folderwatcher for path %v was instructed to close.", folderWatcher.Path)
		folderWatcher.Watcher.Close()
		close(folderWatcher.Done)
		return
	}
}
