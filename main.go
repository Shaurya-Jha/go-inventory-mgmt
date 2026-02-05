package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var store = &Store{items: make(map[int]*Item), nextId: 1}

// CRUD operations

// add item
func (s *Store) add(item *Item) {
	item.Id = s.nextId
	item.DateAdded = time.Now()
	item.IsLowStock = item.Quantity <= item.ReorderAt
	s.items[s.nextId] = item
	s.nextId++
}

// update an item as per item id
func (s *Store) update(id int, item *Item) bool {
	// if item exists
	if old, exists := s.items[id]; exists {
		item.Id = id
		item.DateAdded = old.DateAdded
		// re-calculate low stock
		item.IsLowStock = item.Quantity <= item.ReorderAt
		s.items[id] = item
		return true
	}
	
	return false
}

// delete an item as per item id
func (s *Store) delete(id int, item *Item) bool {
	// check if item exists
	if _, exists := s.items[id]; exists {
		// remove item from map
		delete(s.items, id)
		return true
	}
	
	return false
}

// apply filters
func (s *Store) getFilter(categoryFilter, statusFilter, searchTerm string) []*Item {
	var items []*Item
	searchLower := strings.ToLower(searchTerm)
	
	for _, item := range s.items {
		if categoryFilter != "" && item.Category != categoryFilter {
			continue
		}
		
		if statusFilter == "low" && !item.IsLowStock {
			continue
		}
		
		if statusFilter == "normal" && item.IsLowStock {
			continue
		}
		
		if searchTerm != "" {
			if !strings.Contains(strings.ToLower(item.Name), searchLower) &&
			 !strings.Contains(strings.ToLower(item.SKU), searchLower) &&
			 !strings.Contains(strings.ToLower(item.Supplier), searchLower) { continue }
		}
		
		items = append(items, item)
	}
	
	return items
}

// get inventory stats
func (s *Store) getStats() Stats {
	var stats Stats
	categories := make(map[string]bool)		// map this to -> "category name": true / false
	
	// loop through items in store s
	for _, item := range s.items {
		stats.Total++
		stats.TotalValue += item.Price + float64(item.Quantity)
		
		if item.IsLowStock {
			stats.LowStock++
		}
		
		if item.Category != "" {
			categories[item.Category] = true
		}
	}
	
	stats.Categories = len(categories)
	return stats
}

// get category data
func (s *Store) getCategoryData() []CategoryData {
	categoryMap := make(map[string][]int)		// make map -> "string": [1,2,3]
	
	for _, item := range s.items {
		category := item.Category
		if category == "" {
			category = "Uncategorized"
		}
		categoryMap[category] = append(categoryMap[category], item.LeadTime)
	}
	
	var data []CategoryData
	for category, leadTimes := range categoryMap {
		sum := 0
		for _, leadTime := range leadTimes {
			sum += leadTime
		}
		avgLeadTime := float64(sum) / float64(len(leadTimes))
		data = append(data, CategoryData{
			Name: category,
			Count: len(leadTimes),
			AvgLeadTime: avgLeadTime,
		})
	}
	
	return data
}