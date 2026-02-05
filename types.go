package main

import (
	"time"
)

type Item struct {
	Id int
	Name string
	SKU string
	Quantity int
	Price float64
	Supplier string
	Category string
	ReorderAt int
	LeadTime int
	DateAdded time.Time
	IsLowStock bool
}

type Store struct {
	items map[int]*Item
	nextId int
}

type Stats struct {
	Total int
	LowStock int
	TotalValue float64
	Categories int
}

type CategoryData struct {
	Name string
	Count int
	AvgLeadTime float64
}

type PageData struct {
	Items []*Item
	EditItem *Item
	Stats Stats
	CategoryData []CategoryData
	Filter string
	StatusFilter string
	SearchTerm string
	ActiveTab string
}