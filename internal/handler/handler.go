package handler

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/introl/openlist-ext-web/internal/config"
	"github.com/introl/openlist-ext-web/internal/openlist"
	"github.com/introl/openlist-ext-web/internal/session"
	"gorm.io/gorm"
)

type Handler struct {
	DB           *gorm.DB
	OLClient     *openlist.Client
	SessionMgr   *session.Manager
	TempTokenMgr *TempTokenManager
	Cfg          *config.Config
}

// --- TempToken for share password verification ---

type TempTokenClaims struct {
	ShareCode string `json:"sc"`
	ScopePath string `json:"sp"`
	Exp       int64  `json:"exp"`
}

type TempTokenManager struct {
	secret []byte
}

func NewTempTokenManager() *TempTokenManager {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		panic("failed to generate temp token secret: " + err.Error())
	}
	return &TempTokenManager{secret: secret}
}

func (m *TempTokenManager) Create(shareCode, scopePath string, ttl time.Duration) string {
	claims := TempTokenClaims{
		ShareCode: shareCode,
		ScopePath: scopePath,
		Exp:       time.Now().Add(ttl).Unix(),
	}
	payload, _ := json.Marshal(claims)
	mac := hmacSHA256(m.secret, payload)
	token := base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(mac)
	return token
}

func (m *TempTokenManager) Verify(token string) (*TempTokenClaims, bool) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, false
	}

	expectedMAC := hmacSHA256(m.secret, payload)
	if !hmac.Equal(sig, expectedMAC) {
		return nil, false
	}

	var claims TempTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, false
	}

	if time.Now().Unix() > claims.Exp {
		return nil, false
	}

	return &claims, true
}

func hmacSHA256(secret, data []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(data)
	return mac.Sum(nil)
}

// validatePathScope checks that requestPath is within scopePath.
// Both are normalized to absolute paths before comparison.
func validatePathScope(scopePath, requestPath string) bool {
	scope := path.Clean("/" + scopePath)
	reqPath := path.Clean("/" + requestPath)

	if scope == "/" {
		return true
	}

	if reqPath == scope {
		return true
	}

	return strings.HasPrefix(reqPath, scope+"/")
}

// generateCode creates a secure random alphanumeric code (nanoid-style).
func generateCode(length int) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		panic("failed to generate code: " + err.Error())
	}
	result := make([]byte, length)
	for i, b := range bytes {
		result[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(result)
}

// rewriteDownloadURL rewrites the OpenList internal URL to the public URL.
// Relative paths (internal Docker host) get the host replaced.
// Absolute external URLs (S3, etc.) pass through unchanged.
func rewriteDownloadURL(rawURL, openListURL, publicURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || !parsed.IsAbs() {
		return rawURL
	}

	internal, _ := url.Parse(openListURL)
	public, _ := url.Parse(publicURL)

	if parsed.Host == internal.Host {
		parsed.Scheme = public.Scheme
		parsed.Host = public.Host
	}

	return parsed.String()
}
