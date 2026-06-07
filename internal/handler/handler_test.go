package handler

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/introl/openlist-ext-web/internal/config"
	"github.com/introl/openlist-ext-web/internal/model"
	"github.com/introl/openlist-ext-web/internal/openlist"
	"github.com/introl/openlist-ext-web/internal/session"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestValidatePathScopeRootSelectedItems(t *testing.T) {
	selected := []string{"allowed.txt", "allowed-dir"}

	if !validatePathScope("/", selected, "/") {
		t.Fatal("expected root listing to be allowed")
	}
	if !validatePathScope("/", selected, "/allowed.txt") {
		t.Fatal("expected selected root file to be allowed")
	}
	if !validatePathScope("/", selected, "/allowed-dir/nested.txt") {
		t.Fatal("expected path below selected root directory to be allowed")
	}
	if validatePathScope("/", selected, "/blocked.txt") {
		t.Fatal("expected unselected root file to be denied")
	}
	if validatePathScope("/", selected, "/blocked-dir/nested.txt") {
		t.Fatal("expected path below unselected root directory to be denied")
	}
}

func TestValidatePathScopeNestedSelectedItems(t *testing.T) {
	selected := []string{"allowed"}

	if !validatePathScope("/scope", selected, "/scope") {
		t.Fatal("expected scope listing to be allowed")
	}
	if !validatePathScope("/scope", selected, "/scope/allowed/file.txt") {
		t.Fatal("expected path below selected item to be allowed")
	}
	if validatePathScope("/scope", selected, "/scope/blocked/file.txt") {
		t.Fatal("expected path below unselected item to be denied")
	}
	if validatePathScope("/scope", selected, "/other/allowed/file.txt") {
		t.Fatal("expected path outside scope to be denied")
	}
}

func TestOptionalInt64TracksFieldPresence(t *testing.T) {
	var absent updateShareRequest
	if err := json.Unmarshal([]byte(`{"path":"/docs"}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.MaxVisitCount.Set {
		t.Fatal("expected missing max_visit_count to remain unset")
	}

	var cleared updateShareRequest
	if err := json.Unmarshal([]byte(`{"max_visit_count":null}`), &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.MaxVisitCount.Set || cleared.MaxVisitCount.Value != nil {
		t.Fatal("expected explicit null max_visit_count to be tracked as nil")
	}

	var zeroValue updateShareRequest
	if err := json.Unmarshal([]byte(`{"max_visit_count":0}`), &zeroValue); err != nil {
		t.Fatal(err)
	}
	if !zeroValue.MaxVisitCount.Set || zeroValue.MaxVisitCount.Value != nil {
		t.Fatal("expected zero max_visit_count to be treated as nil (unlimited)")
	}

	var negativeValue updateShareRequest
	if err := json.Unmarshal([]byte(`{"max_visit_count":-1}`), &negativeValue); err != nil {
		t.Fatal(err)
	}
	if !negativeValue.MaxVisitCount.Set || negativeValue.MaxVisitCount.Value != nil {
		t.Fatal("expected negative max_visit_count to be treated as nil (unlimited)")
	}

	var provided updateShareRequest
	if err := json.Unmarshal([]byte(`{"max_visit_count":10}`), &provided); err != nil {
		t.Fatal(err)
	}
	if !provided.MaxVisitCount.Set || provided.MaxVisitCount.Value == nil || *provided.MaxVisitCount.Value != 10 {
		t.Fatal("expected max_visit_count=10 to be parsed correctly")
	}
}

func TestConsumeShareVisitAllowsLastIssuedToken(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.ShareLink{}); err != nil {
		t.Fatal(err)
	}

	maxVisits := int64(1)
	share := model.ShareLink{
		Code:          "test-share",
		Path:          "/",
		Enabled:       true,
		MaxVisitCount: &maxVisits,
	}
	if err := db.Create(&share).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db}
	allowed, err := h.consumeShareVisit(&share)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("expected the final allowed visit to be admitted")
	}
	if share.VisitCount != 1 {
		t.Fatalf("expected visit_count=1, got %d", share.VisitCount)
	}
	if !share.Enabled {
		t.Fatal("expected share to remain enabled so the issued token can be used")
	}

	allowed, err = h.consumeShareVisit(&share)
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("expected visits over the limit to be denied")
	}
	if share.VisitCount != 1 {
		t.Fatalf("expected denied visit not to increment count, got %d", share.VisitCount)
	}
	if !share.Enabled {
		t.Fatal("expected max visits to deny new tokens without revoking existing ones")
	}
}

func TestGetShareConsumesVisitsWithoutRevokingLastToken(t *testing.T) {
	db := newHandlerTestDB(t)
	maxVisits := int64(1)
	share := model.ShareLink{
		Code:          "public-share",
		Path:          "/docs",
		Enabled:       true,
		MaxVisitCount: &maxVisits,
	}
	if err := db.Create(&share).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db, TempTokenMgr: NewTempTokenManager()}
	r := gin.New()
	r.GET("/api/share/:code", h.GetShare)

	first := httptest.NewRecorder()
	r.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/share/public-share", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first response status = %d body = %s", first.Code, first.Body.String())
	}
	firstData := decodeGinData(t, first)
	if firstData["enabled"] != true {
		t.Fatalf("expected first response enabled=true, got %#v", firstData["enabled"])
	}
	if firstData["token"] == "" {
		t.Fatalf("expected first response token, got %#v", firstData)
	}
	if firstData["visit_count"] != float64(1) {
		t.Fatalf("expected visit_count=1, got %#v", firstData["visit_count"])
	}

	second := httptest.NewRecorder()
	r.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/share/public-share", nil))
	if second.Code != http.StatusOK {
		t.Fatalf("second response status = %d body = %s", second.Code, second.Body.String())
	}
	secondData := decodeGinData(t, second)
	if secondData["enabled"] != false {
		t.Fatalf("expected second response enabled=false, got %#v", secondData["enabled"])
	}
	if _, ok := secondData["token"]; ok {
		t.Fatalf("expected second response not to include token, got %#v", secondData)
	}

	var stored model.ShareLink
	if err := db.First(&stored, share.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.VisitCount != 1 || !stored.Enabled {
		t.Fatalf("unexpected stored share after limit: visits=%d enabled=%v", stored.VisitCount, stored.Enabled)
	}
}

func TestVerifyShareOnlyConsumesSuccessfulPassword(t *testing.T) {
	db := newHandlerTestDB(t)
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	maxVisits := int64(1)
	share := model.ShareLink{
		Code:          "private-share",
		Path:          "/docs",
		PasswordHash:  string(hash),
		Enabled:       true,
		MaxVisitCount: &maxVisits,
	}
	if err := db.Create(&share).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db, TempTokenMgr: NewTempTokenManager()}
	r := gin.New()
	r.POST("/api/share/:code/verify", h.VerifyShare)

	wrong := httptest.NewRecorder()
	r.ServeHTTP(wrong, jsonRequest(http.MethodPost, "/api/share/private-share/verify", `{"password":"wrong"}`))
	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d body = %s", wrong.Code, wrong.Body.String())
	}
	var stored model.ShareLink
	if err := db.First(&stored, share.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.VisitCount != 0 {
		t.Fatalf("wrong password should not consume visit, got %d", stored.VisitCount)
	}

	ok := httptest.NewRecorder()
	r.ServeHTTP(ok, jsonRequest(http.MethodPost, "/api/share/private-share/verify", `{"password":"secret"}`))
	if ok.Code != http.StatusOK {
		t.Fatalf("correct password status = %d body = %s", ok.Code, ok.Body.String())
	}
	data := decodeGinData(t, ok)
	if data["token"] == "" {
		t.Fatalf("expected token in successful verify response: %#v", data)
	}

	overLimit := httptest.NewRecorder()
	r.ServeHTTP(overLimit, jsonRequest(http.MethodPost, "/api/share/private-share/verify", `{"password":"secret"}`))
	if overLimit.Code != http.StatusForbidden {
		t.Fatalf("over limit status = %d body = %s", overLimit.Code, overLimit.Body.String())
	}
	if err := db.First(&stored, share.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.VisitCount != 1 || !stored.Enabled {
		t.Fatalf("unexpected stored share after verify limit: visits=%d enabled=%v", stored.VisitCount, stored.Enabled)
	}
}

func TestShareAdminCRUDAndStats(t *testing.T) {
	db := newHandlerTestDB(t)
	h := &Handler{DB: db}
	r := gin.New()
	r.POST("/shares", h.CreateShare)
	r.GET("/shares", h.ListShares)
	r.PUT("/shares/:id", h.UpdateShare)
	r.GET("/stats/shares/:id", h.ShareStats)
	r.POST("/shares/:id/toggle", h.ToggleShare)
	r.DELETE("/shares/:id", h.DeleteShare)

	create := httptest.NewRecorder()
	r.ServeHTTP(create, jsonRequest(http.MethodPost, "/shares", `{"path":"/docs","selected_items":["a.txt"],"password":"pw","max_visit_count":3}`))
	if create.Code != http.StatusOK {
		t.Fatalf("create status = %d body = %s", create.Code, create.Body.String())
	}
	created := decodeGinData(t, create)
	id := uint(created["id"].(float64))
	if created["code"] == "" || created["max_visit_count"] != float64(3) {
		t.Fatalf("unexpected created share: %#v", created)
	}

	list := httptest.NewRecorder()
	r.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/shares", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d body = %s", list.Code, list.Body.String())
	}
	var listEnvelope struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(listEnvelope.Data) != 1 || listEnvelope.Data[0]["has_password"] != true {
		t.Fatalf("unexpected list data: %#v", listEnvelope.Data)
	}

	update := httptest.NewRecorder()
	r.ServeHTTP(update, jsonRequest(http.MethodPut, "/shares/1", `{"selected_items":["b.txt"],"password":"","max_visit_count":null}`))
	if update.Code != http.StatusOK {
		t.Fatalf("update status = %d body = %s", update.Code, update.Body.String())
	}

	stats := httptest.NewRecorder()
	r.ServeHTTP(stats, httptest.NewRequest(http.MethodGet, "/stats/shares/1", nil))
	if stats.Code != http.StatusOK {
		t.Fatalf("stats status = %d body = %s", stats.Code, stats.Body.String())
	}
	statsData := decodeGinData(t, stats)
	if statsData["has_password"] != false || statsData["max_visit_count"] != nil {
		t.Fatalf("unexpected stats after update: %#v", statsData)
	}

	toggle := httptest.NewRecorder()
	r.ServeHTTP(toggle, httptest.NewRequest(http.MethodPost, "/shares/1/toggle", nil))
	if toggle.Code != http.StatusOK {
		t.Fatalf("toggle status = %d body = %s", toggle.Code, toggle.Body.String())
	}

	del := httptest.NewRecorder()
	r.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, "/shares/1", nil))
	if del.Code != http.StatusOK {
		t.Fatalf("delete status = %d body = %s", del.Code, del.Body.String())
	}
	var count int64
	db.Model(&model.ShareLink{}).Where("id = ?", id).Count(&count)
	if count != 0 {
		t.Fatalf("expected share to be deleted, count=%d", count)
	}
}

func TestToggleShareRejectsUnresolvedDisableReasons(t *testing.T) {
	db := newHandlerTestDB(t)
	maxVisits := int64(1)
	past := time.Now().Add(-time.Hour)
	share := model.ShareLink{
		Code:          "exhausted",
		Path:          "/docs",
		Enabled:       false,
		VisitCount:    1,
		MaxVisitCount: &maxVisits,
		ExpiresAt:     &past,
	}
	if err := db.Create(&share).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&share).Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db}
	r := gin.New()
	r.POST("/shares/:id/toggle", h.ToggleShare)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/shares/1/toggle", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("toggle exhausted status = %d body = %s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("访问次数已达上限")) || !bytes.Contains(w.Body.Bytes(), []byte("分享已过期")) {
		t.Fatalf("expected both disable reasons, got %s", w.Body.String())
	}
}

func TestCollectionAdminCRUDAndSubmissions(t *testing.T) {
	db := newHandlerTestDB(t)
	h := &Handler{DB: db}
	r := gin.New()
	r.POST("/collections", h.CreateCollection)
	r.GET("/collections", h.ListCollections)
	r.PUT("/collections/:id", h.UpdateCollection)
	r.POST("/collections/:id/toggle", h.ToggleCollection)
	r.GET("/collections/:id/submissions", h.CollectionSubmissions)
	r.DELETE("/collections/:id", h.DeleteCollection)

	createBody := `{"target_path":"/uploads","form_fields":[{"key":"Name","label":" Name ","required":true}],"max_file_size":1024,"allow_folder":true}`
	create := httptest.NewRecorder()
	r.ServeHTTP(create, jsonRequest(http.MethodPost, "/collections", createBody))
	if create.Code != http.StatusOK {
		t.Fatalf("create collection status = %d body = %s", create.Code, create.Body.String())
	}
	created := decodeGinData(t, create)
	if created["code"] == "" || created["target_path"] != "/uploads" {
		t.Fatalf("unexpected created collection: %#v", created)
	}

	if err := db.Create(&model.Submission{
		CollectionLinkID: 1,
		SubmitterName:    "Alice",
		SubmitterID:      "A001",
		FileName:         "Alice_report.txt",
		FileSize:         10,
	}).Error; err != nil {
		t.Fatal(err)
	}

	list := httptest.NewRecorder()
	r.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/collections", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list collection status = %d body = %s", list.Code, list.Body.String())
	}
	var listEnvelope struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(listEnvelope.Data) != 1 || listEnvelope.Data[0]["submission_count"] != float64(1) {
		t.Fatalf("unexpected collection list: %#v", listEnvelope.Data)
	}

	update := httptest.NewRecorder()
	r.ServeHTTP(update, jsonRequest(http.MethodPut, "/collections/1", `{"target_path":"/next","form_fields":[],"max_file_size":0,"allow_folder":false}`))
	if update.Code != http.StatusOK {
		t.Fatalf("update collection status = %d body = %s", update.Code, update.Body.String())
	}

	submissions := httptest.NewRecorder()
	r.ServeHTTP(submissions, httptest.NewRequest(http.MethodGet, "/collections/1/submissions?page=0&per_page=999", nil))
	if submissions.Code != http.StatusOK {
		t.Fatalf("submissions status = %d body = %s", submissions.Code, submissions.Body.String())
	}
	subData := decodeGinData(t, submissions)
	if subData["total"] != float64(1) || subData["page"] != float64(1) || subData["per_page"] != float64(50) {
		t.Fatalf("unexpected submissions page data: %#v", subData)
	}

	toggle := httptest.NewRecorder()
	r.ServeHTTP(toggle, httptest.NewRequest(http.MethodPost, "/collections/1/toggle", nil))
	if toggle.Code != http.StatusOK {
		t.Fatalf("toggle collection status = %d body = %s", toggle.Code, toggle.Body.String())
	}

	del := httptest.NewRecorder()
	r.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, "/collections/1", nil))
	if del.Code != http.StatusOK {
		t.Fatalf("delete collection status = %d body = %s", del.Code, del.Body.String())
	}
	var submissionCount int64
	db.Model(&model.Submission{}).Where("collection_link_id = ?", 1).Count(&submissionCount)
	if submissionCount != 0 {
		t.Fatalf("expected associated submissions to be deleted, got %d", submissionCount)
	}
}

func TestGetCollectionReportsClosedDeadline(t *testing.T) {
	db := newHandlerTestDB(t)
	past := time.Now().Add(-time.Hour)
	if err := db.Create(&model.CollectionLink{
		Code:       "collect",
		TargetPath: "/uploads",
		Deadline:   &past,
		Enabled:    true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db}
	r := gin.New()
	r.GET("/collect/:code", h.GetCollection)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/collect/collect", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("get collection status = %d body = %s", w.Code, w.Body.String())
	}
	data := decodeGinData(t, w)
	if data["deadline_passed"] != true || data["open"] != false || data["enabled"] != true {
		t.Fatalf("unexpected collection state: %#v", data)
	}
}

func TestLoginMeAndLogoutFlow(t *testing.T) {
	openListServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/login/hash" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"success","data":{"token":"jwt-token"}}`))
	}))
	defer openListServer.Close()

	sessionMgr := session.NewManager(time.Hour)
	defer sessionMgr.Stop()
	h := &Handler{
		OLClient:   openlist.NewClient(openListServer.URL),
		SessionMgr: sessionMgr,
		Cfg: &config.Config{
			JWTRefreshInterval: time.Hour,
			SessionMaxAge:      time.Hour,
		},
	}
	defer h.OLClient.StopRefresher()

	r := gin.New()
	r.POST("/login", h.Login)
	r.GET("/me", func(c *gin.Context) {
		token, err := c.Cookie("session")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401})
			return
		}
		sess, ok := sessionMgr.Get(token)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401})
			return
		}
		c.Set("session", sess)
		h.Me(c)
	})
	r.POST("/logout", h.Logout)

	login := httptest.NewRecorder()
	r.ServeHTTP(login, jsonRequest(http.MethodPost, "/login", `{"username":"admin","password":"password"}`))
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d body = %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != "session" {
		t.Fatalf("expected session cookie, got %#v", cookies)
	}

	meReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	meReq.AddCookie(cookies[0])
	me := httptest.NewRecorder()
	r.ServeHTTP(me, meReq)
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d body = %s", me.Code, me.Body.String())
	}
	meData := decodeGinData(t, me)
	if meData["username"] != "admin" {
		t.Fatalf("unexpected me response: %#v", meData)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/logout", nil)
	logoutReq.AddCookie(cookies[0])
	logout := httptest.NewRecorder()
	r.ServeHTTP(logout, logoutReq)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout status = %d body = %s", logout.Code, logout.Body.String())
	}
	if _, ok := sessionMgr.Get(cookies[0].Value); ok {
		t.Fatal("expected logout to delete session")
	}
}

func TestTempTokenVerifyRoundTripAndRejectsInvalidInput(t *testing.T) {
	mgr := NewTempTokenManager()
	token := mgr.Create("share", "/root", []string{"allowed"}, time.Minute)

	claims, ok := mgr.Verify(token)
	if !ok {
		t.Fatal("expected token to verify")
	}
	if claims.ShareCode != "share" || claims.ScopePath != "/root" || len(claims.SelectedItems) != 1 || claims.SelectedItems[0] != "allowed" {
		t.Fatalf("unexpected claims: %#v", claims)
	}

	if _, ok := mgr.Verify("not-a-token"); ok {
		t.Fatal("expected malformed token to be rejected")
	}
	expired := mgr.Create("share", "/root", nil, -time.Minute)
	if _, ok := mgr.Verify(expired); ok {
		t.Fatal("expected expired token to be rejected")
	}

	otherMgr := NewTempTokenManager()
	if _, ok := otherMgr.Verify(token); ok {
		t.Fatal("expected token signed by another manager to be rejected")
	}
}

func TestAdminFileAndDirProxyHandlers(t *testing.T) {
	openListServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/fs/list":
			if got := r.URL.Query().Get("path"); got != "/docs" {
				t.Fatalf("unexpected list path: %q", got)
			}
			writeOpenListJSON(w, map[string]interface{}{
				"content": []map[string]interface{}{{"name": "file.txt", "size": 1, "is_dir": false}},
				"total":   1,
			})
		case "/api/fs/dirs":
			if got := r.URL.Query().Get("path"); got != "/" {
				t.Fatalf("unexpected dirs path: %q", got)
			}
			writeOpenListJSON(w, []map[string]string{{"name": "docs"}})
		default:
			t.Fatalf("unexpected OpenList path: %s", r.URL.Path)
		}
	}))
	defer openListServer.Close()

	client := openlist.NewClient(openListServer.URL)
	client.SetJWT("jwt-token")
	h := &Handler{OLClient: client}
	r := gin.New()
	r.GET("/files", h.ListFiles)
	r.GET("/dirs", h.ListDirs)

	files := httptest.NewRecorder()
	r.ServeHTTP(files, httptest.NewRequest(http.MethodGet, "/files?path=/docs", nil))
	if files.Code != http.StatusOK {
		t.Fatalf("files status = %d body = %s", files.Code, files.Body.String())
	}

	dirs := httptest.NewRecorder()
	r.ServeHTTP(dirs, httptest.NewRequest(http.MethodGet, "/dirs", nil))
	if dirs.Code != http.StatusOK {
		t.Fatalf("dirs status = %d body = %s", dirs.Code, dirs.Body.String())
	}
}

func TestShareFilesAndProxyDownloadHandlers(t *testing.T) {
	db := newHandlerTestDB(t)
	if err := db.Create(&model.ShareLink{
		Code:          "share",
		Path:          "/scope",
		SelectedItems: model.StringList{"allowed"},
		Enabled:       true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	openListServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/fs/list":
			writeOpenListJSON(w, map[string]interface{}{
				"content": []map[string]interface{}{
					{"name": "allowed", "size": 0, "is_dir": true},
					{"name": "blocked", "size": 0, "is_dir": true},
				},
				"total": 2,
			})
		case "/api/fs/get":
			writeOpenListJSON(w, map[string]interface{}{
				"name":    "file.txt",
				"is_dir":  false,
				"raw_url": openListServerURL(r) + "/d/scope/allowed/file.txt",
			})
		default:
			t.Fatalf("unexpected OpenList path: %s", r.URL.Path)
		}
	}))
	defer openListServer.Close()

	client := openlist.NewClient(openListServer.URL)
	client.SetJWT("jwt-token")
	tokenMgr := NewTempTokenManager()
	token := tokenMgr.Create("share", "/scope", []string{"allowed"}, time.Minute)
	h := &Handler{
		DB:           db,
		OLClient:     client,
		TempTokenMgr: tokenMgr,
		Cfg: &config.Config{
			OpenListURL:       openListServer.URL,
			OpenListPublicURL: "https://files.example",
		},
	}
	r := gin.New()
	r.GET("/share/:code/files", h.ListShareFiles)
	r.GET("/share/:code/file", h.GetShareFile)
	r.GET("/proxy/download", h.ProxyDownload)

	files := httptest.NewRecorder()
	r.ServeHTTP(files, httptest.NewRequest(http.MethodGet, "/share/share/files?path=/scope&token="+token, nil))
	if files.Code != http.StatusOK {
		t.Fatalf("share files status = %d body = %s", files.Code, files.Body.String())
	}
	var filesEnvelope struct {
		Data struct {
			Content []map[string]interface{} `json:"content"`
			Total   int                      `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(files.Body.Bytes(), &filesEnvelope); err != nil {
		t.Fatal(err)
	}
	if filesEnvelope.Data.Total != 1 || filesEnvelope.Data.Content[0]["name"] != "allowed" {
		t.Fatalf("expected selected item filtering, got %#v", filesEnvelope.Data)
	}

	fileInfo := httptest.NewRecorder()
	r.ServeHTTP(fileInfo, httptest.NewRequest(http.MethodGet, "/share/share/file?path=/scope/allowed/file.txt&token="+token, nil))
	if fileInfo.Code != http.StatusOK {
		t.Fatalf("share file status = %d body = %s", fileInfo.Code, fileInfo.Body.String())
	}

	redirect := httptest.NewRecorder()
	r.ServeHTTP(redirect, httptest.NewRequest(http.MethodGet, "/proxy/download?share=share&path=/scope/allowed/file.txt&token="+token, nil))
	if redirect.Code != http.StatusFound {
		t.Fatalf("proxy status = %d body = %s", redirect.Code, redirect.Body.String())
	}
	if got := redirect.Header().Get("Location"); got != "https://files.example/d/scope/allowed/file.txt" {
		t.Fatalf("unexpected redirect location: %s", got)
	}
}

func TestBatchDownloadStreamsZip(t *testing.T) {
	db := newHandlerTestDB(t)
	if err := db.Create(&model.ShareLink{Code: "share", Path: "/scope", Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	downloadServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("file contents"))
	}))
	defer downloadServer.Close()

	openListServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/fs/get":
			requestPath := r.URL.Query().Get("path")
			writeOpenListJSON(w, map[string]interface{}{
				"name":    "file.txt",
				"is_dir":  requestPath == "/scope/dir",
				"raw_url": downloadServer.URL + "/file.txt",
			})
		case "/api/fs/list":
			writeOpenListJSON(w, map[string]interface{}{
				"content": []map[string]interface{}{{"name": "file.txt", "size": 13, "is_dir": false}},
				"total":   1,
			})
		default:
			t.Fatalf("unexpected OpenList path: %s", r.URL.Path)
		}
	}))
	defer openListServer.Close()

	client := openlist.NewClient(openListServer.URL)
	client.SetJWT("jwt-token")
	tokenMgr := NewTempTokenManager()
	token := tokenMgr.Create("share", "/scope", nil, time.Minute)
	h := &Handler{
		DB:           db,
		OLClient:     client,
		TempTokenMgr: tokenMgr,
		Cfg: &config.Config{
			OpenListURL:       openListServer.URL,
			OpenListPublicURL: openListServer.URL,
		},
	}
	r := gin.New()
	r.GET("/batch", h.BatchDownload)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/batch?share=share&paths=/scope/dir&token="+token, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("batch status = %d body = %s", w.Code, w.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 1 || zr.File[0].Name != "dir/file.txt" {
		t.Fatalf("unexpected zip files: %#v", zr.File)
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "file contents" {
		t.Fatalf("unexpected zip file contents: %q", string(body))
	}
}

func TestSubmitToCollectionStoresSubmissionAndUploadsFile(t *testing.T) {
	db := newHandlerTestDB(t)
	if err := db.Create(&model.CollectionLink{
		Code:       "collect",
		TargetPath: "/uploads",
		FormFields: model.FormFields{
			{Key: "name", Label: "Name", Required: true},
			{Key: "id", Label: "ID", Required: true},
		},
		MaxFileSize: 1024,
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	openListServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/fs/form" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("File-Path"); got != "/uploads/Alice_A001_report.txt" {
			t.Fatalf("unexpected upload path: %s", got)
		}
		writeOpenListJSON(w, nil)
	}))
	defer openListServer.Close()

	client := openlist.NewClient(openListServer.URL)
	client.SetJWT("jwt-token")
	h := &Handler{
		DB:       db,
		OLClient: client,
		Cfg:      &config.Config{MaxUploadSize: 2048},
	}
	r := gin.New()
	r.POST("/collect/:code/submit", h.SubmitToCollection)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("field_name", "Alice")
	_ = writer.WriteField("field_id", "A001")
	fileWriter, err := writer.CreateFormFile("file", "report.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fileWriter.Write([]byte("hello"))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/collect/collect/submit", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("submit status = %d body = %s", w.Code, w.Body.String())
	}

	var submission model.Submission
	if err := db.First(&submission).Error; err != nil {
		t.Fatal(err)
	}
	if submission.SubmitterName != "Alice" || submission.SubmitterID != "A001" || submission.FileName != "Alice_A001_report.txt" {
		t.Fatalf("unexpected submission: %#v", submission)
	}
}

func TestSubmitToCollectionRejectsClosedAndInvalidSubmissions(t *testing.T) {
	db := newHandlerTestDB(t)
	if err := db.Create(&model.CollectionLink{
		Code:       "disabled",
		TargetPath: "/uploads",
		Enabled:    true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.CollectionLink{}).Where("code = ?", "disabled").Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.Create(&model.CollectionLink{
		Code:       "required",
		TargetPath: "/uploads",
		FormFields: model.FormFields{
			{Key: "name", Label: "Name", Required: true},
		},
		Enabled: true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	h := &Handler{DB: db, Cfg: &config.Config{MaxUploadSize: 1024}}
	r := gin.New()
	r.POST("/collect/:code/submit", h.SubmitToCollection)

	disabled := httptest.NewRecorder()
	r.ServeHTTP(disabled, multipartRequest(t, "/collect/disabled/submit", nil, nil))
	if disabled.Code != http.StatusForbidden {
		t.Fatalf("disabled collection status = %d body = %s", disabled.Code, disabled.Body.String())
	}

	missingField := httptest.NewRecorder()
	r.ServeHTTP(missingField, multipartRequest(t, "/collect/required/submit", map[string]string{}, map[string]string{"file": "report.txt"}))
	if missingField.Code != http.StatusBadRequest {
		t.Fatalf("missing field status = %d body = %s", missingField.Code, missingField.Body.String())
	}
	if !bytes.Contains(missingField.Body.Bytes(), []byte("Name is required")) {
		t.Fatalf("expected missing field message, got %s", missingField.Body.String())
	}
}

func TestRewriteDownloadURLAndRelativeZipPath(t *testing.T) {
	if got := rewriteDownloadURL("http://openlist:5244/d/file.txt", "http://openlist:5244", "https://files.example"); got != "https://files.example/d/file.txt" {
		t.Fatalf("unexpected rewritten URL: %s", got)
	}
	if got := rewriteDownloadURL("https://s3.example/file.txt", "http://openlist:5244", "https://files.example"); got != "https://s3.example/file.txt" {
		t.Fatalf("external URL should pass through, got %s", got)
	}
	if got := rewriteDownloadURL("/d/file.txt", "http://openlist:5244", "https://files.example"); got != "/d/file.txt" {
		t.Fatalf("relative URL should pass through, got %s", got)
	}

	if got := relativeZipPath("/root", "/root/folder/file.txt"); got != "folder/file.txt" {
		t.Fatalf("unexpected relative zip path: %s", got)
	}
	if got := relativeZipPath("/", "/folder/file.txt"); got != "folder/file.txt" {
		t.Fatalf("unexpected root zip path: %s", got)
	}
	if got := relativeZipPath("/other", "/root/file.txt"); got != "file.txt" {
		t.Fatalf("unexpected outside scope zip path: %s", got)
	}
}

func TestOptionalTimeTracksFieldPresence(t *testing.T) {
	var absent updateShareRequest
	if err := json.Unmarshal([]byte(`{"path":"/docs"}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.ExpiresAt.Set {
		t.Fatal("expected missing expires_at to remain unset")
	}

	var cleared updateShareRequest
	if err := json.Unmarshal([]byte(`{"expires_at":null}`), &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.ExpiresAt.Set || cleared.ExpiresAt.Value != nil {
		t.Fatal("expected explicit null expires_at to be tracked")
	}

	var provided updateShareRequest
	if err := json.Unmarshal([]byte(`{"expires_at":"2026-05-23T12:00:00Z"}`), &provided); err != nil {
		t.Fatal(err)
	}
	if !provided.ExpiresAt.Set || provided.ExpiresAt.Value == nil {
		t.Fatal("expected provided expires_at to be parsed")
	}
}

func newHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.ShareLink{}, &model.CollectionLink{}, &model.Submission{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func jsonRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func multipartRequest(t *testing.T, target string, fields map[string]string, files map[string]string) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	for fieldName, fileName := range files {
		fileWriter, err := writer.CreateFormFile(fieldName, fileName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fileWriter.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, target, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func decodeGinData(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var envelope struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Code != http.StatusOK {
		t.Fatalf("unexpected envelope code: %d", envelope.Code)
	}
	return envelope.Data
}

func writeOpenListJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "success",
		"data":    data,
	})
}

func openListServerURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
