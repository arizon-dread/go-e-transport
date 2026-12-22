package sender

import (
	"bytes"
	"context"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/arizon-dread/go-e-transport/models"
	"github.com/arizon-dread/go-e-transport/pkg/config"
	"github.com/arizon-dread/go-e-transport/pkg/monitor"
)

func getReq(path string) (*http.Request, error) {
	if req, err := getReqFromFilePath(path); err != nil {
		log.Printf("unable to create request from file path, %v", err)
		return nil, err
	}
}

func getReqFromFilePath(path string) (*http.Request, error) {
	cfg := config.GetConfig()
	fragments := strings.Split(path, string(os.PathSeparator))
	// loop over path fragments, find recipient and prodduct, send msg.
	addr := ""
	var err error
	product := models.Product{}
	req, err := http.NewRequestWithContext(context.TODO(), http.MethodPost, "", nil)
	if err != nil {
		log.Printf("unable to create request, %v", err)
		return nil, err
	}
	for _, part := range fragments {
		for _, r := range cfg.Recipients {
			if strings.EqualFold(part, r.Name) {
				addr, err = url.JoinPath(addr, r.URL)
				if err != nil {
					log.Printf("unable to parse url from %v", r.URL)
					return nil, err
				}
			}
		}
		for _, p := range cfg.Products {
			if strings.EqualFold(part, p.Name) {
				addr, err := url.JoinPath(addr, p.Value)
				if err != nil {
					log.Printf("unable to parse url from %v%v", addr, p.Value)
					return nil, err
				}
				product = p
			}
		}
		files, isLeaf, err := monitor.FindSubDirs(part)
		if err != nil && isLeaf {
		}
	}
	u, err := url.Parse(addr)
	if err != nil {
		log.Printf("unable to pars url string (%v) into *url.URL", addr)
	}
	if product.Meta != nil {
		q := strings.Split(*product.Meta, "=")
		if len(q) == 2 {
			u.Query().Add(q[0], q[1])
		}
	}
	req.URL = u
	return req, nil
}

func getBodyFromFiles(files []os.DirEntry) (*bytes.Buffer, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for _, f := range files {
		part, err := writer.CreateFormFile(f.Name(), f.Name())
		if err != nil {
			log.Printf("unable to create FormFile from filename, %v", err)
			return nil, err
		}
		if
	}
}
