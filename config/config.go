package config

import "os"

type MapConfig struct {
	BaseURL string
	APIKey string
	PricePer100Meters int
}

func LoadMapConfig() MapConfig {
	baseURL := os.Getenv("MAP_IR_BASE_URL")
	if baseURL == "" {
		baseURL = "https://map.ir/"
	}

	apiKey := os.Getenv("MAP_IR_API_KEY")
	if apiKey == "" {
		apiKey = "eyJ0eXAiOiJKV1QiLCJhbGciOiJSUzI1NiIsImp0aSI6IjI4NzliMTE1NjE5MDNjZWExMzc3YTEwZmRkY2VhZjJkOGY4ZDk0ZDhmYWM2ZmU1ZjBkN2I1YjNhY2MxMTRiY2E2NDhlZWZjZmEwOTUzN2JjIn0.eyJhdWQiOiIzNjA2NSIsImp0aSI6IjI4NzliMTE1NjE5MDNjZWExMzc3YTEwZmRkY2VhZjJkOGY4ZDk0ZDhmYWM2ZmU1ZjBkN2I1YjNhY2MxMTRiY2E2NDhlZWZjZmEwOTUzN2JjIiwiaWF0IjoxNzY2NTc0MzkzLCJuYmYiOjE3NjY1NzQzOTMsImV4cCI6MTc2OTA3OTk5Mywic3ViIjoiIiwic2NvcGVzIjpbImJhc2ljIl19.g4x8u-40w9iC2gJQZLwtq07pq2jtNgr0Zg3jPgfBXWBJ-byspf0DMyVJqQD9Pa-wZDJN9oTKAcswBamsbOtjPs3p5WHuYxRHBnhYHT1VQE89MSfPHGg40HiPXf5Uxui-YPi7gQYNTctMbI3iEwS3dAXk1HfdZdyQocxH6Ojfz4oMUsiLIyMy8se3Ni_lDFk6PozMl0S5cQFvnUmk2cdhy_x-zBI54RH9qAPJeTynw-Ql6xHBbzJDDW5rRdgfCQI7Nqo3khQjNBFp5JJ1VU4d2GNYOPtr6AjWIX5pvMolcuKKdrA-QD-a7dpO8kGJ6voM8KGuWqs73-ClO9MLVGqANA"
	}

	return MapConfig {
		BaseURL: baseURL,
		APIKey: apiKey,
		PricePer100Meters: 1000,
	}
}