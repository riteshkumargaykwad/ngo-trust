package storage

import (
	"context"
	"crypto/sha1" //nolint:gosec
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocal_SaveOpenDelete(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	require.NoError(t, err)
	ctx := context.Background()

	saved, err := l.Save(ctx, SaveInput{Folder: "covers", FileName: "a.png", MIME: "image/png", Data: []byte("pngdata")})
	require.NoError(t, err)
	assert.Equal(t, "covers/a.png", saved.Key)

	o, err := l.Open(ctx, saved.Key)
	require.NoError(t, err)
	b, _ := io.ReadAll(o.Reader)
	_ = o.Reader.Close()
	assert.Equal(t, "pngdata", string(b))
	assert.Empty(t, o.RedirectURL)

	require.NoError(t, l.Delete(ctx, saved.Key))
	_, err = l.Open(ctx, saved.Key)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.NoError(t, l.Delete(ctx, saved.Key), "deleting a missing file is not an error")
}

func TestLocal_LeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	l, _ := NewLocal(dir)
	_, err := l.Save(context.Background(), SaveInput{Folder: "docs", FileName: "x.pdf", Data: []byte("x")})
	require.NoError(t, err)
	entries, _ := os.ReadDir(filepath.Join(dir, "docs"))
	require.Len(t, entries, 1)
	assert.Equal(t, "x.pdf", entries[0].Name())
}

func TestLocal_RejectsPathTraversal(t *testing.T) {
	base := t.TempDir()
	l, _ := NewLocal(filepath.Join(base, "uploads"))
	secret := filepath.Join(base, "secret.txt")
	require.NoError(t, os.WriteFile(secret, []byte("top secret"), 0o600))

	for _, key := range []string{"../secret.txt", "covers/../../secret.txt", "/etc/passwd", `..\secret.txt`, "covers/..\\..\\secret.txt",
		"", ".", "..", "covers/./a.png", "covers//a.png", "a\x00b"} {
		_, err := l.Open(context.Background(), key)
		assert.ErrorIs(t, err, ErrNotFound, "key %q must not open anything", key)
	}
	_, err := l.Save(context.Background(), SaveInput{Folder: "..", FileName: "evil.txt", Data: []byte("x")})
	assert.Error(t, err)
	_, statErr := os.Stat(filepath.Join(base, "evil.txt"))
	assert.True(t, os.IsNotExist(statErr), "nothing was written outside the upload dir")
}

// ---------------------------------------------------------------- Cloudinary
func TestCloudinary_SignsAndUploads(t *testing.T) {
	var gotSig, gotPublicID, gotTS, gotKey, gotFile, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1_1/democloud/auto/upload", r.URL.Path)
		require.NoError(t, r.ParseMultipartForm(1<<20))
		gotSig, gotPublicID, gotTS, gotKey = r.FormValue("signature"), r.FormValue("public_id"), r.FormValue("timestamp"), r.FormValue("api_key")
		f, hdr, err := r.FormFile("file")
		require.NoError(t, err)
		b, _ := io.ReadAll(f)
		gotFile, gotCT = string(b), hdr.Header.Get("Content-Type")
		_ = json.NewEncoder(w).Encode(map[string]string{"secure_url": "https://res.cloudinary.com/democloud/image/upload/v1/covers/abc.png", "public_id": gotPublicID})
	}))
	defer srv.Close()

	c := NewCloudinary("democloud", "KEY123", "SECRET456", srv.URL)
	c.now = func() time.Time { return time.Unix(1700000000, 0) }
	st, err := c.Save(context.Background(), SaveInput{Folder: "covers", FileName: "abc.png", MIME: "image/png", Data: []byte("PNGBYTES")})
	require.NoError(t, err)
	assert.Equal(t, "https://res.cloudinary.com/democloud/image/upload/v1/covers/abc.png", st.Key)

	assert.Equal(t, "covers/abc", gotPublicID, "extension is dropped from the public id")
	assert.Equal(t, "1700000000", gotTS)
	assert.Equal(t, "KEY123", gotKey)
	assert.Equal(t, "PNGBYTES", gotFile)
	assert.Equal(t, "image/png", gotCT)
	sum := sha1.Sum([]byte("public_id=covers/abc&timestamp=1700000000SECRET456")) //nolint:gosec
	assert.Equal(t, hex.EncodeToString(sum[:]), gotSig, "Cloudinary signature: sha1(sorted params + secret)")
	assert.NotContains(t, gotSig, "SECRET456", "the secret itself is never sent")
}

func TestCloudinary_ReportsErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid Signature"}}`))
	}))
	defer srv.Close()
	_, err := NewCloudinary("c", "k", "s", srv.URL).Save(context.Background(), SaveInput{Folder: "f", FileName: "a.pdf", Data: []byte("x")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid Signature")

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"secure_url":"http://insecure.example/a.png"}`))
	}))
	defer srv2.Close()
	_, err = NewCloudinary("c", "k", "s", srv2.URL).Save(context.Background(), SaveInput{Folder: "f", FileName: "a.png", Data: []byte("x")})
	assert.Error(t, err, "a non-https url is refused")
}

func TestCloudinary_OpenRedirectsAndDeleteIsNoop(t *testing.T) {
	c := NewCloudinary("c", "k", "s", "")
	o, err := c.Open(context.Background(), "https://res.cloudinary.com/x.png")
	require.NoError(t, err)
	assert.Equal(t, "https://res.cloudinary.com/x.png", o.RedirectURL)
	_, err = c.Open(context.Background(), "covers/local-style-key.png")
	assert.ErrorIs(t, err, ErrNotFound)
	assert.NoError(t, c.Delete(context.Background(), "anything"))
}
