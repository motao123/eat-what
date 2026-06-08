package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"ninimenu/internal/config"
	"ninimenu/internal/database"
	"ninimenu/internal/middleware"
	"ninimenu/internal/models"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupDishHandlerTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Dish{},
		&models.MealRecord{},
		&models.Favorite{},
		&models.Quote{},
		&models.Achievement{},
		&models.UserAchievement{},
		&models.AchievementEvent{},
		&models.BlindBox{},
		&models.Setting{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	database.DB = db
	config.C = config.Config{
		AppPassword:   "app-secret",
		AdminPassword: "admin-secret",
		JWTSecret:     "0123456789abcdef0123456789abcdef",
		JWTExpire:     "1h",
		RepeatDays:    3,
	}
}

func appRequest(t *testing.T, router http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	token, err := middleware.GenerateAppToken()
	if err != nil {
		t.Fatalf("generate app token: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

type dishResponseDTO struct {
	ID         uint            `json:"id"`
	Name       string          `json:"name"`
	MealType   string          `json:"meal_type"`
	Difficulty string          `json:"difficulty"`
	Enabled    bool            `json:"enabled"`
	Images     json.RawMessage `json:"images"`
}

func TestDishListDetailAndCreateRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupDishHandlerTestDB(t)

	if err := database.DB.Create(&[]models.Dish{
		{Name: "番茄炒蛋", Category: "家常菜", MealType: "lunch", Taste: "咸鲜", Enabled: true, Ingredients: `["番茄","鸡蛋"]`, Seasonings: `[]`, Steps: `[]`, Tags: `["快手"]`, Images: `[]`},
		{Name: "红烧牛肉", Category: "硬菜", MealType: "dinner", Taste: "浓郁", Enabled: true, Ingredients: `[]`, Seasonings: `[]`, Steps: `[]`, Tags: `[]`, Images: `[]`},
		{Name: "隐藏菜", Category: "家常菜", MealType: "all", Taste: "清淡", Ingredients: `[]`, Seasonings: `[]`, Steps: `[]`, Tags: `[]`, Images: `[]`},
	}).Error; err != nil {
		t.Fatalf("seed dishes: %v", err)
	}
	if err := database.DB.Model(&models.Dish{}).Where("name = ?", "隐藏菜").Update("enabled", false).Error; err != nil {
		t.Fatalf("disable hidden dish: %v", err)
	}

	r := gin.New()
	app := r.Group("/api", middleware.AppAuthMiddleware())
	app.GET("/dishes", GetDishes)
	app.GET("/dishes/:id", GetDish)
	admin := r.Group("/api", middleware.AuthMiddleware())
	admin.POST("/dishes", CreateDish)

	w := performJSONRequest(r, http.MethodGet, "/api/dishes", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized dishes status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	w = appRequest(t, r, http.MethodGet, "/api/dishes?enabled=1&meal_type=lunch&pageSize=10", "")
	if w.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var listRes struct {
		Code int `json:"code"`
		Data struct {
			Items []dishResponseDTO `json:"items"`
			Total int64             `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if listRes.Code != 0 || listRes.Data.Total != 1 || len(listRes.Data.Items) != 1 || listRes.Data.Items[0].Name != "番茄炒蛋" {
		t.Fatalf("unexpected list response: %+v", listRes)
	}

	w = appRequest(t, r, http.MethodGet, "/api/dishes/1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("detail status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var detailRes struct {
		Code int             `json:"code"`
		Data dishResponseDTO `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &detailRes); err != nil {
		t.Fatalf("decode detail response: %v", err)
	}
	if detailRes.Data.Name != "番茄炒蛋" {
		t.Fatalf("detail dish = %+v, want 番茄炒蛋", detailRes.Data)
	}

	w = performJSONRequest(r, http.MethodPost, "/api/dishes", `{"name":"未授权菜"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("create without admin token status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	token, err := middleware.GenerateToken()
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/dishes", strings.NewReader(`{"name":"清炒西兰花","category":"素菜"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("create status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var createRes struct {
		Code int             `json:"code"`
		Data dishResponseDTO `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createRes); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if createRes.Data.Name != "清炒西兰花" || createRes.Data.MealType != "all" || createRes.Data.Difficulty != "easy" || !createRes.Data.Enabled {
		t.Fatalf("unexpected created dish defaults: %+v", createRes.Data)
	}
}

func TestPickRoutesRequireAppAuthAndReturnContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupDishHandlerTestDB(t)

	if err := database.DB.Create(&[]models.Dish{
		{Name: "午餐菜", MealType: "lunch", Enabled: true, Ingredients: `[]`, Seasonings: `[]`, Steps: `[]`, Tags: `[]`, Images: `[]`},
		{Name: "万能菜", MealType: "all", Enabled: true, Ingredients: `[]`, Seasonings: `[]`, Steps: `[]`, Tags: `[]`, Images: `[]`},
	}).Error; err != nil {
		t.Fatalf("seed dishes: %v", err)
	}
	if err := database.DB.Create(&models.Quote{Content: "好好吃饭", Scene: "lunch", Enabled: true}).Error; err != nil {
		t.Fatalf("seed quote: %v", err)
	}

	r := gin.New()
	app := r.Group("/api", middleware.AppAuthMiddleware())
	app.POST("/pick/lunch", PickLunch)

	w := performJSONRequest(r, http.MethodPost, "/api/pick/lunch?count=1", "{}")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("pick without app token status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	w = appRequest(t, r, http.MethodPost, "/api/pick/lunch?count=1", "{}")
	if w.Code != http.StatusOK {
		t.Fatalf("pick status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var res struct {
		Code int `json:"code"`
		Data struct {
			Dishes []dishResponseDTO `json:"dishes"`
			Quote  string            `json:"quote"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode pick response: %v", err)
	}
	if res.Code != 0 || len(res.Data.Dishes) != 1 || res.Data.Dishes[0].Name == "" || res.Data.Quote == "" {
		t.Fatalf("unexpected pick contract: %+v", res)
	}
}
