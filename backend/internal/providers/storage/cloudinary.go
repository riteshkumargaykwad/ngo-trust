package storage

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // Cloudinary's signed-upload API requires SHA-1
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// Cloudinary stores files in Cloudinary using signed REST uploads (no SDK needed).
// The stored key is the file's secure https URL, so Open can simply redirect to it.
type Cloudinary struct {
	cloud, apiKey, apiSecret string
	baseURL                  string
	client                   *http.Client
	now                      func() time.Time
}

// NewCloudinary creates the provider. baseURL may be empty (defaults to the public API);
// tests point it at a local fake server.
func NewCloudinary(cloud, apiKey, apiSecret, baseURL string) *Cloudinary {
	if baseURL == "" {
		baseURL = "https://api.cloudinary.com"
	}
	return &Cloudinary{
		cloud: cloud, apiKey: apiKey, apiSecret: apiSecret,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 30 * time.Second},
		now:     time.Now,
	}
}

// sign implements Cloudinary's signature: sha1 of "k1=v1&k2=v2" (sorted) + secret.
func (c *Cloudinary) sign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	// simple insertion sort keeps this dependency-free
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j-1] > keys[j]; j-- {
			keys[j-1], keys[j] = keys[j], keys[j-1]
		}
	}
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "&") + c.apiSecret)) //nolint:gosec
	return hex.EncodeToString(sum[:])
}

type uploadResponse struct {
	SecureURL string `json:"secure_url"`
	PublicID  string `json:"public_id"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Save uploads the file and returns its secure URL as the key.
func (c *Cloudinary) Save(ctx context.Context, in SaveInput) (Stored, error) {
	publicID := strings.TrimSuffix(path.Join(in.Folder, in.FileName), path.Ext(in.FileName))
	ts := strconv.FormatInt(c.now().Unix(), 10)
	signature := c.sign(map[string]string{"public_id": publicID, "timestamp": ts})

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range map[string]string{"api_key": c.apiKey, "timestamp": ts, "public_id": publicID, "signature": signature} {
		if err := w.WriteField(k, v); err != nil {
			return Stored{}, err
		}
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, in.FileName))
	h.Set("Content-Type", in.MIME)
	part, err := w.CreatePart(h)
	if err != nil {
		return Stored{}, err
	}
	if _, err := part.Write(in.Data); err != nil {
		return Stored{}, err
	}
	if err := w.Close(); err != nil {
		return Stored{}, err
	}

	endpoint := fmt.Sprintf("%s/v1_1/%s/auto/upload", c.baseURL, url.PathEscape(c.cloud))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return Stored{}, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := c.client.Do(req)
	if err != nil {
		return Stored{}, fmt.Errorf("cloudinary upload: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	var out uploadResponse
	_ = json.Unmarshal(raw, &out)
	if res.StatusCode != http.StatusOK || out.SecureURL == "" {
		msg := "unexpected response"
		if out.Error != nil {
			msg = out.Error.Message
		}
		return Stored{}, fmt.Errorf("cloudinary upload failed (%d): %s", res.StatusCode, msg)
	}
	if !strings.HasPrefix(out.SecureURL, "https://") {
		return Stored{}, fmt.Errorf("cloudinary returned a non-https url")
	}
	return Stored{Key: out.SecureURL}, nil
}

// Open redirects clients to the Cloudinary URL.
func (c *Cloudinary) Open(_ context.Context, key string) (Opened, error) {
	if !strings.HasPrefix(key, "https://") {
		return Opened{}, ErrNotFound
	}
	return Opened{RedirectURL: key}, nil
}

// Delete is intentionally a no-op: uploaded evidence must stay available for audits, and
// Cloudinary assets are removed from its dashboard if ever needed.
func (c *Cloudinary) Delete(context.Context, string) error { return nil }
