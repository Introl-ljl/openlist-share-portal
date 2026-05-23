package openlist

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client

	jwtMu        sync.RWMutex
	jwtToken     string
	credMu       sync.RWMutex
	username     string
	passwordHash string

	refresher   *Refresher
	refresherMu sync.Mutex
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) EnsureRefresher(interval time.Duration) {
	c.refresherMu.Lock()
	defer c.refresherMu.Unlock()
	if c.refresher != nil {
		return
	}
	c.refresher = NewRefresher(c, interval)
	c.refresher.Start()
}

func (c *Client) StopRefresher() {
	c.refresherMu.Lock()
	defer c.refresherMu.Unlock()
	if c.refresher != nil {
		c.refresher.Stop()
		c.refresher = nil
	}
}

func (c *Client) SetCredentials(username, passwordHash string) {
	c.credMu.Lock()
	defer c.credMu.Unlock()
	c.username = username
	c.passwordHash = passwordHash
}

func (c *Client) SetJWT(token string) {
	c.jwtMu.Lock()
	defer c.jwtMu.Unlock()
	c.jwtToken = token
}

func (c *Client) GetJWT() string {
	c.jwtMu.RLock()
	defer c.jwtMu.RUnlock()
	return c.jwtToken
}

// LoginHash calls POST /api/auth/login/hash, stores the JWT, and returns it.
func (c *Client) LoginHash(username, passwordHash string) (string, error) {
	if err := c.login(username, passwordHash); err != nil {
		return "", err
	}
	return c.GetJWT(), nil
}

// login performs the actual login request.
func (c *Client) login(username, passwordHash string) error {
	body := map[string]string{"username": username, "password": passwordHash}
	jsonBody, _ := json.Marshal(body)

	resp, err := c.httpClient.Post(c.baseURL+"/api/auth/login/hash", "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    *struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return fmt.Errorf("login response parse failed: %w", err)
	}
	if result.Code != 200 || result.Data == nil || result.Data.Token == "" {
		return fmt.Errorf("openlist login failed (code=%d): %s", result.Code, result.Message)
	}

	c.SetJWT(result.Data.Token)
	return nil
}

// lazyRefresh re-authenticates with stored credentials on 401.
func (c *Client) lazyRefresh() error {
	c.credMu.RLock()
	username, passwordHash := c.username, c.passwordHash
	c.credMu.RUnlock()

	if username == "" || passwordHash == "" {
		return fmt.Errorf("no credentials available for refresh")
	}
	return c.login(username, passwordHash)
}

// doRequestWithRetry sends a request with exponential backoff (1s/2s/4s)
// and lazy JWT refresh on 401.
func (c *Client) doRequestWithRetry(method, endpoint string, body []byte, auth bool) (*http.Response, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		var reader io.Reader
		if body != nil {
			reader = bytes.NewReader(body)
		}

		req, err := http.NewRequest(method, c.baseURL+endpoint, reader)
		if err != nil {
			lastErr = fmt.Errorf("create request: %w", err)
			continue
		}

		if auth {
			if jwt := c.GetJWT(); jwt != "" {
				req.Header.Set("Authorization", jwt)
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed (attempt %d): %w", attempt, err)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized && auth {
			resp.Body.Close()
			if refreshErr := c.lazyRefresh(); refreshErr != nil {
				lastErr = fmt.Errorf("auth refresh failed (attempt %d): %w", attempt, refreshErr)
				time.Sleep(time.Duration(attempt) * time.Second)
				continue
			}
			// Retry with fresh JWT
			continue
		}

		return resp, nil
	}
	return nil, lastErr
}

// decodeResponse parses the standard OpenList response wrapper.
func decodeResponse(resp *http.Response, data interface{}) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	var result struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	if result.Code != 200 {
		return fmt.Errorf("openlist error (code=%d): %s", result.Code, result.Message)
	}
	if data != nil && len(result.Data) > 0 {
		if err := json.Unmarshal(result.Data, data); err != nil {
			return fmt.Errorf("parse data: %w", err)
		}
	}
	return nil
}

// --- API methods ---

type FileItem struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	IsDir    bool   `json:"is_dir"`
	Modified string `json:"modified"`
}

type FilesListData struct {
	Content  []FileItem `json:"content"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PerPage  int        `json:"per_page"`
	Readme   string     `json:"readme"`
	Write    bool       `json:"write"`
	Provider string     `json:"provider"`
}

func (c *Client) ListFiles(path, password string, page, perPage int) (*FilesListData, error) {
	values := url.Values{}
	values.Set("path", path)
	if password != "" {
		values.Set("password", password)
	}
	if page > 0 {
		values.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		values.Set("per_page", strconv.Itoa(perPage))
	}

	resp, err := c.doRequestWithRetry("GET", "/api/fs/list?"+values.Encode(), nil, true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data FilesListData
	if err := decodeResponse(resp, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

type FileGetData struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	IsDir     bool   `json:"is_dir"`
	Modified  string `json:"modified"`
	RawURL    string `json:"raw_url"`
	Provider  string `json:"provider"`
	Thumbnail string `json:"thumbnail"`
}

func (c *Client) GetFile(path string) (*FileGetData, error) {
	values := url.Values{}
	values.Set("path", path)
	resp, err := c.doRequestWithRetry("GET", "/api/fs/get?"+values.Encode(), nil, true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data FileGetData
	if err := decodeResponse(resp, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

type DirItem struct {
	Name string `json:"name"`
}

func (c *Client) ListDirs(path string) ([]DirItem, error) {
	values := url.Values{}
	values.Set("path", path)
	resp, err := c.doRequestWithRetry("GET", "/api/fs/dirs?"+values.Encode(), nil, true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data []DirItem
	if err := decodeResponse(resp, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []DirItem{}, nil
	}
	return data, nil
}

func (c *Client) FormUploadReader(targetDir, fileName string, fileContent io.ReadSeeker) error {
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := fileContent.Seek(0, io.SeekStart); err != nil {
			return fmt.Errorf("seek upload content: %w", err)
		}

		unauthorized, err := c.formUploadReaderOnce(targetDir, fileName, fileContent)
		if !unauthorized {
			return err
		}

		if refreshErr := c.lazyRefresh(); refreshErr != nil {
			return fmt.Errorf("auth refresh failed: %w", refreshErr)
		}
	}

	return fmt.Errorf("upload failed after auth refresh")
}

func (c *Client) formUploadReaderOnce(targetDir, fileName string, fileContent io.Reader) (bool, error) {
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	writeErrCh := make(chan error, 1)

	go func() {
		fw, err := w.CreateFormFile("file", filepath.Base(fileName))
		if err == nil {
			_, err = io.Copy(fw, fileContent)
		}
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}

		if err != nil {
			_ = pw.CloseWithError(err)
			writeErrCh <- err
			return
		}
		writeErrCh <- pw.Close()
	}()

	req, err := http.NewRequest("PUT", c.baseURL+"/api/fs/form", pr)
	if err != nil {
		_ = pr.CloseWithError(err)
		return false, fmt.Errorf("create upload request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("File-Path", path.Join(targetDir, fileName))
	if jwt := c.GetJWT(); jwt != "" {
		req.Header.Set("Authorization", jwt)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		_ = pr.CloseWithError(err)
		<-writeErrCh
		return false, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	writeErr := <-writeErrCh
	if resp.StatusCode == http.StatusUnauthorized {
		return true, nil
	}
	if writeErr != nil {
		return false, fmt.Errorf("write upload content: %w", writeErr)
	}

	var result struct {
		Code int `json:"code"`
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	json.Unmarshal(bodyBytes, &result)
	if result.Code != 200 {
		return false, fmt.Errorf("upload failed (code=%d)", result.Code)
	}
	return false, nil
}
