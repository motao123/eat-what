package handlers

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"ninimenu/internal/config"
	"ninimenu/internal/middleware"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func validPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func performMultipartUpload(router http.Handler, filename string, contentType string, content []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="image"; filename="`+filename+`"`)
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		panic(err)
	}
	if _, err := part.Write(content); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}

	token, err := middleware.GenerateToken()
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload/image", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func setupUploadTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	config.C = config.Config{
		AdminPassword:  "admin-secret",
		JWTSecret:      "0123456789abcdef0123456789abcdef",
		JWTExpire:      "1h",
		UploadDir:      filepath.Join(root, "uploads"),
		BackupDir:      filepath.Join(root, "backups"),
		MaxUploadSize:  2 * 1024 * 1024,
		CompressMaxDim: 1600,
		JpegQuality:    85,
	}
	r := gin.New()
	r.POST("/upload/image", middleware.AuthMiddleware(), UploadImage)
	return r
}

func TestUploadImageValidatesDetectedContentType(t *testing.T) {
	r := setupUploadTest(t)

	w := performMultipartUpload(r, "avatar.jpg", "image/jpeg", []byte("not an image"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("fake image status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}

	w = performMultipartUpload(r, "avatar.jpg", "image/jpeg", validPNGBytes(t))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("mismatched image status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestUploadImageAcceptsValidImageAndNormalizesOutput(t *testing.T) {
	r := setupUploadTest(t)

	w := performMultipartUpload(r, "avatar.png", "image/png", validPNGBytes(t))
	if w.Code != http.StatusOK {
		t.Fatalf("valid png status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var res struct {
		Code int `json:"code"`
		Data struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Code != 0 || res.Data.URL == "" || filepath.Ext(res.Data.Filename) != ".jpg" {
		t.Fatalf("unexpected upload response: %+v", res)
	}
}

func TestUploadImageRejectsUnsupportedExtensionAndContentType(t *testing.T) {
	r := setupUploadTest(t)

	w := performMultipartUpload(r, "avatar.gif", "image/gif", []byte("GIF89a"))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("gif status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}

	w = performMultipartUpload(r, "avatar.png", "text/plain", validPNGBytes(t))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("wrong header status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}
