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

const pageTemplate = ""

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
func (s *Store) getFiltered(categoryFilter, statusFilter, searchTerm string) []*Item {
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

// parse form
func parseForm (req *http.Request) (*Item, error) {
	// convert datatype
	quantity, _ := strconv.Atoi(req.FormValue("quantity"))
	price, _ := strconv.ParseFloat(req.FormValue("price"), 64)
	reorder, _ := strconv.Atoi(req.FormValue("reorder"))
	leadtime, _ := strconv.Atoi(req.FormValue("leadtime"))
	
	return &Item{
		Name: req.FormValue("name"),
		SKU: req.FormValue("sku"),
		Quantity: quantity,
		Price: price,
		Supplier: req.FormValue("supplier"),
		Category: req.FormValue("category"),
		ReorderAt: reorder,
		LeadTime: leadtime,
	}, nil
}

// http handlers
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("page").Parse(pageTemplate))
	activeTab := r.URL.Query().Get("tab")
	data := PageData{
		Items: store.getFiltered(r.URL.Query().Get("category"), r.URL.Query().Get("status"), r.URL.Query().Get("search")),
		Stats: store.getStats(),
		CategoryData: store.getCategoryData(),
		Filter: r.URL.Query().Get("category"),
		StatusFilter: r.URL.Query().Get("status"),
		SearchTerm: r.URL.Query().Get("search"),
		ActiveTab: activeTab,
	}
	
	tmpl.Execute(w, data)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	item, _ := parseForm(r)
	store.add(item)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/edit/"))
	item := store.items[id]
	tmpl := template.Must(template.New("page").Parse(pageTemplate))
	data := PageData{
		Items: store.getFiltered("", "", ""),
		EditItem: item,
		Stats: store.getStats(),
		CategoryData: store.getCategoryData(),
	}
	tmpl.Execute(w, data)
}

func updateHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/update/"))
	item, _ := parseForm(r)
	store.update(id, item)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/delete/"))
	store.delete(id, store.items[id])
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main(){
	items := []*Item{
		{Name: "macbook pro", SKU: "mbp001", Quantity: 15, Price: 1299.99, Supplier: "Apple Inc", Category: "Electronics", ReorderAt: 5, LeadTime: 7},
		{Name: "office chair", SKU: "chr001", Quantity: 3, Price: 199.99, Supplier: "Furniture Ltd", Category: "Office", ReorderAt: 8, LeadTime: 14},
		{Name: "wireless mouse", SKU: "mse001", Quantity: 25, Price: 29.99, Supplier: "Logitech", Category: "Electronics", ReorderAt: 10, LeadTime:5},
		{Name: "coffee beans", SKU: "cof001", Quantity: 2, Price: 15.99, Supplier: "Roasters Inc", Category: "Food", ReorderAt: 15, LeadTime: 3},
		{Name: "laptop stand", SKU: "lps001", Quantity: 8, Price: 49.99, Supplier: "Tech Accessories", Category: "Electronics", ReorderAt: 6, LeadTime: 8},
	}
	
	for _, item := range items {
		store.add(item)
	}
	
	// http endpoints
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/edit/", editHandler)
	http.HandleFunc("/update/", updateHandler)
	http.HandleFunc("/delete/", deleteHandler)
	
	fmt.Println("Inventory Management System running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}