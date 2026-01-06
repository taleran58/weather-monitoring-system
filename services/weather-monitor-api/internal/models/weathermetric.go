package models

type WeatherMetric struct {
	ID string `json:"id"`
	Name     string `json:"name"`
	Temp     int `json:"temp"`
	Wind     int `json:"wind"`
	Humidity int `json:"humidity"`
}
