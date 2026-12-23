package config

import (
	"log"
	"os"

	"github.com/arizon-dread/go-e-transport/models"
	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

var (
	config  models.Config
	watcher *fsnotify.Watcher
)

var path = "./conf/config.yaml"

// InitConfig is run by the initFunction and exits if it fails.
// If app starts, config is loaded.

func InitConfig() {
	loadConfig()
	var err error
	watcher, err = fsnotify.NewWatcher()
	if err != nil {
		log.Printf("unable to watch config file for changes, restart app to add new flows")
	} else {
		err := watcher.Add(path)
		if err != nil {
			log.Printf("unable to watch config file for changes, restart app to add new flows, %v", err)
		}
		go func() {
			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						log.Printf("got non-ok event from watcher")
						return
					}
					if event.Has(fsnotify.Write) {
						loadConfig()
					}
					if event.Has(fsnotify.Remove) {
						b, err := yaml.Marshal(config)
						if err != nil {
							log.Printf("the config was deleted, attempted to marshal config into writable stream but failed, %v", err)
						}
						err = os.WriteFile(path, b, 0o666)
						if err != nil {
							log.Printf("failed writing config after delete, %v", err)
						}
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						log.Printf("did not get ok status when reading error from config file watcher, %v", err)
						return
					}
					log.Printf("error from config file watcher, %v", err)
				}
			}
		}()
	}
}

func loadConfig() {
	confFile, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read config, %v", err)
	}
	err = yaml.Unmarshal(confFile, &config)
	if err != nil {
		log.Fatalf("unable to unmarshal config.yaml into go struct, %v", err)
	}
}

func GetConfig() models.Config {
	return config
}

func GetOutbox() string {
	outbox := "./outbox"
	if len(config.FolderPaths["outbox"]) > 0 {
		outbox = config.FolderPaths["outbox"]
	}
	return outbox
}
