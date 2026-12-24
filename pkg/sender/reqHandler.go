package sender

import (
	"bytes"
	"context"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/arizon-dread/go-e-transport/models"
	"github.com/arizon-dread/go-e-transport/pkg/config"
	"github.com/arizon-dread/go-e-transport/pkg/dirlister"
	//"github.com/arizon-dread/go-e-transport/pkg/monitor"
)

func GetReq(path string) (*http.Request, string, error) {
	req, tempPath, err := getReqFromFilePath(path)
	if err != nil {
		log.Printf("unable to create request from file path, %v", err)
		return nil, "", err
	}
	return req, tempPath, nil
}

func getReqFromFilePath(path string) (*http.Request, string, error) {
	cfg := config.GetConfig()
	fragments := strings.Split(path, string(os.PathSeparator))
	// loop over path fragments, find recipient and prodduct, send msg.
	addr := ""
	var err error
	product := models.Product{}
	recipient := models.Recipient{}
	var req *http.Request
	var tempPath string
	for _, part := range fragments {

		if recipient.Name == "" {
			for _, r := range cfg.Recipients {
				if strings.EqualFold(part, r.Name) {
					addr, err = url.JoinPath(addr, r.URL)
					if err != nil {
						log.Printf("unable to parse url from %v", r.URL)
						return nil, "", err
					}
					recipient = r
					continue
				}
			}
		}
		if product.Name == "" {
			for _, p := range recipient.Products {
				if strings.EqualFold(part, p.Name) {
					addr, err := url.JoinPath(addr, p.Value)
					if err != nil {
						log.Printf("unable to parse url from %v%v", addr, p.Value)
						return nil, "", err
					}
					product = p
					continue
				}
			}
		}
		files, isLeaf, err := dirlister.FindSubDirs(part)
		if err == nil && isLeaf {
			// declare vars so we can use existing tempPath
			var buf *bytes.Buffer
			var contentType string

			buf, contentType, tempPath, err = getBodyFromFiles(files, path)
			if err != nil {
				log.Printf("unable to create a bytes.Buffer body from files in path: %v, err: %v", path, err)
				return nil, "", err
			}
			req, err = http.NewRequestWithContext(context.TODO(), http.MethodPost, "", buf)
			if err != nil {
				log.Printf("unable to create request, %v", err)
				return nil, "", err
			}
			req.Header.Set("Content-Type", contentType)
		}
	}
	u, err := url.Parse(addr)
	if err != nil {
		log.Printf("unable to pars url string (%v) into *url.URL", addr)
	}
	if product.Meta != nil {
		q := u.Query()
		for _, m := range product.Meta {
			q.Add(m.Name, m.Value)
		}
		u.RawQuery = q.Encode()
	}
	req.URL = u
	return req, tempPath, nil
}

func getBodyFromFiles(files []os.DirEntry, dirPath string) (buf *bytes.Buffer, parentFolder string, tempPath string, err error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	cfg := config.GetConfig()
	temp := "./temp"
	if len(cfg.FolderPaths["temp"]) > 0 {
		temp = cfg.FolderPaths["temp"]
	}
	tempPath = filepath.Join(temp, filepath.Base(dirPath))
	for _, f := range files {

		fp := filepath.Join(tempPath, f.Name())
		os.Rename(filepath.Join(dirPath, f.Name()), fp)

		file, err := os.Open(fp)
		if err != nil {
			log.Printf("unable to open file %v", fp)
			writer.Close()
			return nil, "", "", err
		}
		defer file.Close()
		part, err := writer.CreateFormFile(f.Name(), filepath.Base(fp))
		if err != nil {
			log.Printf("unable to create FormFile from filename, %v", err)
			writer.Close()
			return nil, "", "", err
		}
		if _, err := io.Copy(part, file); err != nil {
			log.Printf("unable to copy file into mimepart, %v", err)
			writer.Close()
			return nil, "", "", err
		}
		file.Close()
	}
	t := writer.FormDataContentType()
	writer.Close()
	return body, t, tempPath, nil
}
