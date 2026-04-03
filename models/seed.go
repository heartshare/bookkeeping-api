package models

import (
	"bookkeeping-api/config"

	"gorm.io/gorm/clause"
)

type seedCategory struct {
	Name      string
	Icon      string
	Color     string
	Type      string
	SortOrder int
}

var expenseSeeds = []seedCategory{
	{"餐饮", "restaurant-outline", "#FF6B6B", "expense", 1},
	{"交通", "car-outline", "#4ECDC4", "expense", 2},
	{"购物", "bag-outline", "#45B7D1", "expense", 3},
	{"住房", "home-outline", "#96CEB4", "expense", 4},
	{"娱乐", "game-controller-outline", "#FFEAA7", "expense", 5},
	{"医疗", "medkit-outline", "#DDA0DD", "expense", 6},
	{"教育", "book-outline", "#98D8C8", "expense", 7},
	{"通讯", "call-outline", "#F7DC6F", "expense", 8},
	{"日用", "basket-outline", "#AED6F1", "expense", 9},
	{"人情", "gift-outline", "#F1948A", "expense", 10},
	{"运动", "fitness-outline", "#82E0AA", "expense", 11},
	{"宠物", "paw-outline", "#D7BDE2", "expense", 12},
}

var incomeSeeds = []seedCategory{
	{"工资", "wallet-outline", "#27AE60", "income", 1},
	{"兼职", "briefcase-outline", "#2ECC71", "income", 2},
	{"投资", "trending-up-outline", "#1ABC9C", "income", 3},
	{"红包", "heart-outline", "#E74C3C", "income", 4},
	{"其他", "ellipsis-horizontal-outline", "#95A5A6", "income", 5},
}

func SeedCategories() {
	var count int64
	config.DB.Model(&Category{}).Where("is_default = ?", true).Count(&count)
	if count > 0 {
		return
	}

	var categories []Category
	for _, s := range expenseSeeds {
		categories = append(categories, Category{Name: s.Name, Icon: s.Icon, Color: s.Color, Type: s.Type, IsDefault: true, SortOrder: s.SortOrder})
	}
	for _, s := range incomeSeeds {
		categories = append(categories, Category{Name: s.Name, Icon: s.Icon, Color: s.Color, Type: s.Type, IsDefault: true, SortOrder: s.SortOrder})
	}

	config.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&categories)
}
