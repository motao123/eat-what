package services

import (
	"math/rand"
	"ninimenu/internal/config"
	"ninimenu/internal/database"
	"ninimenu/internal/models"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupPickServiceTest(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(&models.Dish{}, &models.MealRecord{}, &models.Quote{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	database.DB = db
	config.C = config.Config{RepeatDays: 3}

	fixedNow := time.Date(2026, 6, 8, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return fixedNow }
	newRand = func() *rand.Rand { return rand.New(rand.NewSource(1)) }

	t.Cleanup(func() {
		nowFunc = time.Now
		newRand = func() *rand.Rand {
			return rand.New(rand.NewSource(nowFunc().UnixNano()))
		}
	})
}

func TestPickDishesFiltersRecentAndFallsBackWhenPoolEmpty(t *testing.T) {
	setupPickServiceTest(t)

	dishes := []models.Dish{
		{ID: 1, Name: "recent lunch", MealType: "lunch", Enabled: true},
		{ID: 2, Name: "dinner only", MealType: "dinner", Enabled: true},
	}
	if err := database.DB.Create(&dishes).Error; err != nil {
		t.Fatalf("seed dishes: %v", err)
	}
	if err := database.DB.Create(&models.MealRecord{
		DishID:   1,
		DishName: "recent lunch",
		MealType: "lunch",
		MealDate: "2026-06-07",
	}).Error; err != nil {
		t.Fatalf("seed recent record: %v", err)
	}

	picked, err := PickDishes("lunch", 1, true)
	if err != nil {
		t.Fatalf("PickDishes returned error: %v", err)
	}
	if len(picked) != 1 || picked[0].ID != 1 {
		t.Fatalf("PickDishes fallback = %+v, want recent lunch after all lunch candidates are recent", picked)
	}
}

func TestPickTomorrowDishesClampsCountAndAppliesProfile(t *testing.T) {
	setupPickServiceTest(t)

	dishes := []models.Dish{
		{ID: 1, Name: "slow stew", MealType: "dinner", Enabled: true, CookTime: 90, Difficulty: "hard", Taste: "浓郁"},
		{ID: 2, Name: "quick tofu", MealType: "dinner", Enabled: true, CookTime: 15, Difficulty: "easy", Taste: "清淡"},
		{ID: 3, Name: "quick soup", MealType: "all", Enabled: true, CookTime: 20, Difficulty: "easy", Category: "汤品"},
	}
	if err := database.DB.Create(&dishes).Error; err != nil {
		t.Fatalf("seed dishes: %v", err)
	}

	picked, err := PickTomorrowDishes(TomorrowPickOptions{MealType: "dinner", Profile: "quick", Count: 20})
	if err != nil {
		t.Fatalf("PickTomorrowDishes returned error: %v", err)
	}
	if len(picked) != 2 {
		t.Fatalf("picked len = %d, want 2 quick dishes", len(picked))
	}
	for _, dish := range picked {
		if !matchesTomorrowProfile(dish, "quick") {
			t.Fatalf("picked dish %+v does not match quick profile", dish)
		}
	}
}

func TestPickTomorrowDishesFallsBackFromExcludedProfile(t *testing.T) {
	setupPickServiceTest(t)

	dishes := []models.Dish{
		{ID: 1, Name: "favorite", MealType: "lunch", Enabled: true, Favorite: true},
		{ID: 2, Name: "regular", MealType: "lunch", Enabled: true},
	}
	if err := database.DB.Create(&dishes).Error; err != nil {
		t.Fatalf("seed dishes: %v", err)
	}

	picked, err := PickTomorrowDishes(TomorrowPickOptions{MealType: "lunch", Profile: "favorite", Count: 1, ExcludeIDs: []uint{1}})
	if err != nil {
		t.Fatalf("PickTomorrowDishes returned error: %v", err)
	}
	if len(picked) != 1 || picked[0].ID != 2 {
		t.Fatalf("picked = %+v, want fallback regular dish when favorite is excluded", picked)
	}
}

func TestContainsTasteSupportsCommonSeparators(t *testing.T) {
	if !containsTaste("鲜、微辣/咸", "辣") {
		t.Fatalf("containsTaste should match target across common separators")
	}
	if containsTaste("清淡", "辣") {
		t.Fatalf("containsTaste should not match absent target")
	}
}
