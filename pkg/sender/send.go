package sender

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/arizon-dread/go-e-transport/pkg/config"
)

// takes a recipient's subfolder in outbox and loops over each product
func Send(req *http.Request, parentFolder string, tempPath string) error {
	cfg := config.GetConfig()
	// Send
	c, err := getClient()
	if err != nil {
		return err
	}
	errFolder := ""
	res, err := c.Do(req)
	if err != nil || res.StatusCode > 299 {
		if len(cfg.FolderPaths["error"]) > 0 {
			errFolder = cfg.FolderPaths["error"]
		} else {
			errFolder = "./error/"
		}
		errFolder = filepath.Join(errFolder, parentFolder)
		os.Rename(tempPath, errFolder)
	}

	// put files in temp dir, then in error or archive depending on status
	return nil
}

func getClient() (*http.Client, error) {
	conf := config.GetConfig()
	caTrust, err := os.ReadFile(conf.Certs.CATrust)
	if err != nil {
		log.Printf("failed to read ca-trust, %v", err)
		return &http.Client{}, err
	}
	caCertPool := x509.NewCertPool()
	if ok := caCertPool.AppendCertsFromPEM(caTrust); !ok {
		log.Printf("failed to append ca-trust to certpool.")
		return &http.Client{}, fmt.Errorf("Failed to load ca-trust")
	}

	tlsCertificates, err := tls.LoadX509KeyPair(conf.Certs.ClientCerts.Cert, conf.Certs.ClientCerts.Key)
	if err != nil {
		log.Printf("failed loading client keypair, %v", err)
		return &http.Client{}, err
	}
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:      caCertPool,
				Certificates: []tls.Certificate{tlsCertificates},
			},
		},
	}
	return client, nil
}
