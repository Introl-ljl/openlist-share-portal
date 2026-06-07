package openlist

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginHashStoresJWT(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/login/hash" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["username"] != "admin" || body["password"] != "hash" {
			t.Fatalf("unexpected login body: %#v", body)
		}
		writeJSON(w, map[string]interface{}{
			"code":    200,
			"message": "success",
			"data": map[string]string{
				"token": "jwt-token",
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL + "/")
	token, err := client.LoginHash("admin", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if token != "jwt-token" || client.GetJWT() != "jwt-token" {
		t.Fatalf("unexpected token: %q stored %q", token, client.GetJWT())
	}
}

func TestLoginHashRejectsInvalidResponses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{
			"code":    401,
			"message": "bad credentials",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	if _, err := client.LoginHash("admin", "bad"); err == nil {
		t.Fatal("expected login error")
	}
}

func TestListFilesEncodesQueryAndAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/fs/list" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "jwt-token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		if got := r.URL.Query().Get("path"); got != "/a b" {
			t.Fatalf("unexpected path query: %q", got)
		}
		if got := r.URL.Query().Get("password"); got != "pw" {
			t.Fatalf("unexpected password query: %q", got)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Fatalf("unexpected page query: %q", got)
		}
		if got := r.URL.Query().Get("per_page"); got != "50" {
			t.Fatalf("unexpected per_page query: %q", got)
		}
		writeJSON(w, map[string]interface{}{
			"code":    200,
			"message": "success",
			"data": map[string]interface{}{
				"content": []map[string]interface{}{{"name": "file.txt", "size": 12, "is_dir": false}},
				"total":   1,
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetJWT("jwt-token")
	data, err := client.ListFiles("/a b", "pw", 2, 50)
	if err != nil {
		t.Fatal(err)
	}
	if data.Total != 1 || len(data.Content) != 1 || data.Content[0].Name != "file.txt" {
		t.Fatalf("unexpected list data: %#v", data)
	}
}

func TestGetFileRefreshesJWTAfterUnauthorized(t *testing.T) {
	var getAttempts int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/fs/get":
			getAttempts++
			if getAttempts == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if got := r.Header.Get("Authorization"); got != "fresh-token" {
				t.Fatalf("unexpected authorization after refresh: %q", got)
			}
			writeJSON(w, map[string]interface{}{
				"code":    200,
				"message": "success",
				"data": map[string]interface{}{
					"name":    "file.txt",
					"raw_url": "https://example/file.txt",
				},
			})
		case "/api/auth/login/hash":
			writeJSON(w, map[string]interface{}{
				"code":    200,
				"message": "success",
				"data": map[string]string{
					"token": "fresh-token",
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetJWT("stale-token")
	client.SetCredentials("admin", "hash")
	data, err := client.GetFile("/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	if data.Name != "file.txt" || getAttempts != 2 {
		t.Fatalf("unexpected data/attempts: %#v %d", data, getAttempts)
	}
}

func TestListDirsReturnsEmptySliceForNullData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{
			"code":    200,
			"message": "success",
			"data":    nil,
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	dirs, err := client.ListDirs("/")
	if err != nil {
		t.Fatal(err)
	}
	if dirs == nil || len(dirs) != 0 {
		t.Fatalf("expected empty non-nil dirs slice, got %#v", dirs)
	}
}

func TestFormUploadReaderRetriesAfterUnauthorized(t *testing.T) {
	var uploadAttempts int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/fs/form":
			uploadAttempts++
			if uploadAttempts == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if got := r.Header.Get("Authorization"); got != "fresh-token" {
				t.Fatalf("unexpected authorization after refresh: %q", got)
			}
			if got := r.Header.Get("File-Path"); got != "/target/folder/file.txt" {
				t.Fatalf("unexpected File-Path: %q", got)
			}
			if err := r.ParseMultipartForm(1024); err != nil {
				t.Fatal(err)
			}
			file, header, err := r.FormFile("file")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			body, err := io.ReadAll(file)
			if err != nil {
				t.Fatal(err)
			}
			if header.Filename != "file.txt" || string(body) != "contents" {
				t.Fatalf("unexpected uploaded file %q %q", header.Filename, string(body))
			}
			writeJSON(w, map[string]interface{}{"code": 200})
		case "/api/auth/login/hash":
			writeJSON(w, map[string]interface{}{
				"code":    200,
				"message": "success",
				"data": map[string]string{
					"token": "fresh-token",
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetJWT("stale-token")
	client.SetCredentials("admin", "hash")

	if err := client.FormUploadReader("/target", "folder/file.txt", strings.NewReader("contents")); err != nil {
		t.Fatal(err)
	}
	if uploadAttempts != 2 {
		t.Fatalf("expected two upload attempts, got %d", uploadAttempts)
	}
}

func TestDecodeResponseErrors(t *testing.T) {
	resp := &http.Response{Body: io.NopCloser(strings.NewReader(`not-json`))}
	if err := decodeResponse(resp, nil); err == nil {
		t.Fatal("expected JSON parse error")
	}

	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"code":500,"message":"boom"}`))}
	if err := decodeResponse(resp, nil); err == nil {
		t.Fatal("expected wrapper code error")
	}

	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"code":200,"data":{"name":123}}`))}
	var data struct {
		Name string `json:"name"`
	}
	if err := decodeResponse(resp, &data); err == nil {
		t.Fatal("expected data parse error")
	}
}

func writeJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		panic(err)
	}
}
