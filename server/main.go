package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Platform    string  `json:"platform"`
	Region      string  `json:"region"`
	Genre       string  `json:"genre"`
	Description string  `json:"description"`
	Image       string  `json:"image"`
	Rating      float64 `json:"rating"`
	Reviews     int     `json:"reviews"`
	Badge       string  `json:"badge"`
	Offers      []Offer `json:"offers"`
}
type Offer struct {
	Seller   string  `json:"seller"`
	Price    float64 `json:"price"`
	Original float64 `json:"original"`
	Delivery string  `json:"delivery"`
	Rating   float64 `json:"rating"`
	Key      string  `json:"key"`
}
type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Order struct {
	ID      string    `json:"id"`
	UserID  string    `json:"userId"`
	Created string    `json:"created"`
	Total   float64   `json:"total"`
	Items   []Product `json:"items"`
	Status  string    `json:"status"`
}
type Store struct {
	Users  []User  `json:"users"`
	Orders []Order `json:"orders"`
}

var mu sync.Mutex
var store = Store{}
var sessions = map[string]string{}
var products = []Product{
	{"elden-ring", "Elden Ring: Shadow of the Erdtree", "Steam", "GLOBAL", "Action RPG", "A vast expansion for the critically acclaimed action RPG. Enter the Land of Shadow.", "https://images.unsplash.com/photo-1511512578047-dfb367046420?w=900&q=80", 4.9, 1842, "TOP SELLER", []Offer{{"GameVault", 34.91, 39.99, "Instant delivery", 4.9, "ER-SHADOW-7K4M-2P9X"}, {"PixelKeys", 36.20, 39.99, "Instant delivery", 4.8, "ER-SHADOW-9F2D-8Q1L"}, {"DigitalDen", 37.49, 39.99, "Instant delivery", 4.7, "ER-SHADOW-1A8Z-6B3V"}}},
	{"cyberpunk-2077", "Cyberpunk 2077", "Steam", "EUROPE", "RPG", "Become an urban mercenary in Night City, a city obsessed with power, glamour and body modification.", "https://images.unsplash.com/photo-1542751371-adc38448a05e?w=900&q=80", 4.7, 963, "-36%", []Offer{{"GameVault", 19.14, 29.99, "Instant delivery", 4.9, "CP77-7K4M-2P9X"}, {"KeyPlanet", 20.12, 29.99, "Instant delivery", 4.6, "CP77-9F2D-8Q1L"}}},
	{"helldivers-2", "HELLDIVERS 2", "Steam", "GLOBAL", "Action", "The galaxy's last line of offence. Enlist in the Helldivers and fight for freedom across a hostile galaxy.", "https://images.unsplash.com/photo-1550745165-9bc0b252726f?w=900&q=80", 4.8, 721, "HOT", []Offer{{"PixelKeys", 27.49, 39.99, "Instant delivery", 4.8, "HD2-4P9X-7K4M"}, {"GameVault", 28.19, 39.99, "Instant delivery", 4.9, "HD2-8Q1L-9F2D"}}},
	{"baldurs-gate-3", "Baldur's Gate 3", "Steam", "GLOBAL", "RPG", "Gather your party and return to the Forgotten Realms in a tale of fellowship and betrayal.", "https://images.unsplash.com/photo-1493711662062-fa541fadf7c8?w=900&q=80", 4.9, 1440, "AWARD WINNER", []Offer{{"DigitalDen", 41.99, 59.99, "Instant delivery", 4.7, "BG3-7K4M-2P9X"}, {"KeyPlanet", 43.50, 59.99, "Instant delivery", 4.6, "BG3-9F2D-8Q1L"}}},
	{"minecraft-java", "Minecraft: Java & Bedrock Edition", "Microsoft", "GLOBAL", "Sandbox", "Create, explore and survive in an infinite blocky world with friends.", "https://images.unsplash.com/photo-1607513746994-51f730a0c1b2?w=900&q=80", 4.8, 2143, "BEST VALUE", []Offer{{"GameVault", 22.90, 29.99, "Instant delivery", 4.9, "MC-7K4M-2P9X"}}},
	{"fc-25", "EA SPORTS FC 25", "EA App", "EUROPE", "Sports", "Build your dream squad and experience the world's game with new tactical intelligence.", "https://images.unsplash.com/photo-1579952363873-27f3bade9f55?w=900&q=80", 4.4, 302, "-42%", []Offer{{"KeyPlanet", 34.99, 59.99, "Instant delivery", 4.6, "FC25-9F2D-8Q1L"}}},
}

func init() {
	os.MkdirAll("data", 0755)
	b, _ := os.ReadFile("data/store.json")
	if len(b) > 0 {
		_ = json.Unmarshal(b, &store)
	}
}
func save() {
	b, _ := json.MarshalIndent(store, "", "  ")
	_ = os.WriteFile("data/store.json", b, 0644)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func body(r *http.Request, v any) error {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
func token() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func currentUser(r *http.Request) *User {
	t := r.Header.Get("Authorization")
	t = strings.TrimPrefix(t, "Bearer ")
	id := sessions[t]
	for i := range store.Users {
		if store.Users[i].ID == id {
			return &store.Users[i]
		}
	}
	return nil
}
func distance(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i, ca := range a {
		cur := make([]int, len(b)+1)
		cur[0] = i + 1
		for j, cb := range b {
			cost := 0
			if ca != cb {
				cost = 1
			}
			cur[j+1] = min(cur[j]+1, prev[j+1]+1, prev[j]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
func min(a ...int) int {
	m := a[0]
	for _, v := range a[1:] {
		if v < m {
			m = v
		}
	}
	return m
}
func search(q, name string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	name = strings.ToLower(name)
	if q == "" {
		return true
	}
	if strings.Contains(name, q) {
		return true
	}
	words := strings.Fields(name)
	for _, w := range words {
		if distance(q, w) <= 2 || (len(q) > 4 && distance(q, w) <= 3) {
			return true
		}
	}
	return false
}
func productsHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := q.Get("q")
	platform := q.Get("platform")
	region := q.Get("region")
	sortBy := q.Get("sort")
	max, _ := strconv.ParseFloat(q.Get("max"), 64)
	result := []Product{}
	for _, p := range products {
		if !search(query, p.Name) || (platform != "" && platform != "All" && p.Platform != platform) || (region != "" && region != "All" && p.Region != region) {
			continue
		}
		price := p.Offers[0].Price
		for _, o := range p.Offers {
			if o.Price < price {
				price = o.Price
			}
		}
		if max > 0 && price > max {
			continue
		}
		result = append(result, p)
	}
	sort.Slice(result, func(i, j int) bool {
		pi := result[i].Offers[0].Price
		pj := result[j].Offers[0].Price
		if sortBy == "price-desc" {
			return pi > pj
		}
		if sortBy == "rating" {
			return result[i].Rating > result[j].Rating
		}
		return pi < pj
	})
	writeJSON(w, map[string]any{"products": result, "total": len(result)})
}
func authHandler(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email, Password string }
	_ = body(r, &in)
	mu.Lock()
	defer mu.Unlock()
	if r.URL.Path == "/api/auth/register" {
		for _, u := range store.Users {
			if u.Email == in.Email {
				http.Error(w, "Email already registered", 409)
				return
			}
		}
		u := User{token(), in.Name, in.Email, in.Password}
		store.Users = append(store.Users, u)
		save()
		t := token()
		sessions[t] = u.ID
		writeJSON(w, map[string]any{"token": t, "user": map[string]string{"name": u.Name, "email": u.Email}})
		return
	}
	for _, u := range store.Users {
		if u.Email == in.Email && u.Password == in.Password {
			t := token()
			sessions[t] = u.ID
			writeJSON(w, map[string]any{"token": t, "user": map[string]string{"name": u.Name, "email": u.Email}})
			return
		}
	}
	http.Error(w, "Invalid email or password", 401)
}
func api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	if r.Method == "OPTIONS" {
		return
	}
	path := r.URL.Path
	if path == "/api/products" {
		productsHandler(w, r)
		return
	}
	if path == "/api/auth/login" || path == "/api/auth/register" {
		authHandler(w, r)
		return
	}
	if path == "/api/me" {
		u := currentUser(r)
		if u == nil {
			http.Error(w, "Unauthorized", 401)
			return
		}
		writeJSON(w, map[string]string{"name": u.Name, "email": u.Email})
		return
	}
	if path == "/api/home" {
		writeJSON(w, map[string]any{"hero": map[string]string{"eyebrow": "THE ULTIMATE GAME MARKETPLACE", "title": "Play more. Pay less.", "subtitle": "Discover the best digital games, keys and DLC from trusted sellers worldwide.", "cta": "Explore best sellers"}, "blocks": []any{
			map[string]any{"type": "best-sellers", "title": "Trending now", "subtitle": "Players are picking these up today", "productIds": []string{"elden-ring", "helldivers-2", "baldurs-gate-3", "cyberpunk-2077"}},
			map[string]any{"type": "deals", "title": "Sharp prices, zero compromise", "subtitle": "Limited-time offers from verified sellers", "productIds": []string{"fc-25", "minecraft-java", "cyberpunk-2077"}},
		}})
		return
	}
	if strings.HasPrefix(path, "/api/products/") {
		id := strings.TrimPrefix(path, "/api/products/")
		for _, p := range products {
			if p.ID == id {
				writeJSON(w, p)
				return
			}
		}
		http.NotFound(w, r)
		return
	}
	if path == "/api/checkout" && r.Method == "POST" {
		u := currentUser(r)
		if u == nil {
			http.Error(w, "Sign in required", 401)
			return
		}
		var in struct {
			ProductIDs []string `json:"productIds"`
		}
		_ = body(r, &in)
		var items []Product
		var total float64
		for _, id := range in.ProductIDs {
			for _, p := range products {
				if p.ID == id {
					items = append(items, p)
					total += p.Offers[0].Price
				}
			}
		}
		o := Order{ID: "EN-" + strings.ToUpper(token()[:8]), UserID: u.ID, Created: "Dec 07, 2026", Total: total, Items: items, Status: "Delivered"}
		mu.Lock()
		store.Orders = append(store.Orders, o)
		save()
		mu.Unlock()
		writeJSON(w, o)
		return
	}
	if path == "/api/orders" {
		u := currentUser(r)
		if u == nil {
			http.Error(w, "Sign in required", 401)
			return
		}
		var out []Order
		for _, o := range store.Orders {
			if o.UserID == u.ID {
				out = append(out, o)
			}
		}
		writeJSON(w, out)
		return
	}
	http.NotFound(w, r)
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", api)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") || strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".css") || r.URL.Path == "/manus-routes.json" {
			http.FileServer(http.Dir("dist")).ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join("dist", "index.html"))
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("EnebaMart API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
