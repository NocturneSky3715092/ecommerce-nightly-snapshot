package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiBase = "https://api.infrai.cc"

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error json.RawMessage `json:"error"`
}

type infraiAPI struct {
	storage storageAPI
}

type storageAPI struct {
	bucket bucketAPI
	object objectAPI
}

type bucketAPI struct {
	create func(bucket string) error
}

type objectAPI struct {
	put  func(bucket, key string, payload []byte) error
	list func(bucket string) ([]json.RawMessage, error)
}

// Client stores snapshots through the small Infrai storage surface.
type Client struct {
	apiKey string
	infrai infraiAPI
}

// New reads the bearer credential once for a command invocation.
func New(apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	c := &Client{apiKey: apiKey}
	c.infrai.storage.bucket.create = func(bucket string) error {
		return c.call("POST", "/v1/storage/bucket/create", map[string]string{"bucket": bucket}, stableKey("bucket", bucket), nil)
	}
	c.infrai.storage.object.put = func(bucket, key string, payload []byte) error {
		path := "/v1/storage/object/put/" + segment(bucket) + "/" + segment(key)
		body := map[string]string{"data_base64": base64.StdEncoding.EncodeToString(payload)}
		return c.call("PUT", path, body, stableKey("object", bucket, key, string(payload)), nil)
	}
	c.infrai.storage.object.list = func(bucket string) ([]json.RawMessage, error) {
		path := "/v1/storage/object/list/" + segment(bucket)
		var result struct {
			Items []json.RawMessage `json:"items"`
		}
		if err := c.call("GET", path, nil, "", &result); err != nil {
			return nil, err
		}
		return result.Items, nil
	}
	return c, nil
}

// Store writes one dated snapshot after creating its destination bucket.
func (c *Client) Store(bucket, key string, rows []map[string]any) (int, error) {
	if err := c.infrai.storage.bucket.create(bucket); err != nil {
		return 0, err
	}
	payload, err := json.Marshal(struct {
		CapturedAt string           `json:"captured_at"`
		Orders     []map[string]any `json:"orders"`
	}{CapturedAt: time.Now().UTC().Format(time.RFC3339), Orders: rows})
	if err != nil {
		return 0, err
	}
	if err := c.infrai.storage.object.put(bucket, key, payload); err != nil {
		return 0, err
	}
	items, err := c.infrai.storage.object.list(bucket)
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

func (c *Client) call(method, path string, body any, idempotencyKey string, out any) error {
	var encoded []byte
	var err error
	if body != nil {
		encoded, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(method, apiBase+path, bytes.NewReader(encoded))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+apiKeyFromClient(c))
		req.Header.Set("Content-Type", "application/json")
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		if response.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			delay := retryDelay(response, attempt)
			response.Body.Close()
			time.Sleep(delay)
			continue
		}
		contents, readErr := io.ReadAll(response.Body)
		response.Body.Close()
		if readErr != nil {
			return readErr
		}
		var reply envelope
		if err := json.Unmarshal(contents, &reply); err != nil {
			return err
		}
		if !reply.OK {
			return fmt.Errorf("Infrai request rejected: %s", strings.TrimSpace(string(reply.Error)))
		}
		if out != nil && len(reply.Data) != 0 {
			return json.Unmarshal(reply.Data, out)
		}
		return nil
	}
	return fmt.Errorf("request retry limit reached")
}

func apiKeyFromClient(c *Client) string {
	return c.apiKey
}

func retryDelay(response *http.Response, attempt int) time.Duration {
	if value := response.Header.Get("Retry-After"); value != "" {
		if seconds, err := time.ParseDuration(value + "s"); err == nil {
			return seconds
		}
	}
	return time.Duration(250*(1<<attempt)) * time.Millisecond
}

func stableKey(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, ":")))
	return fmt.Sprintf("snapshot-%x", sum[:])
}

func segment(value string) string {
	return url.PathEscape(value)
}
