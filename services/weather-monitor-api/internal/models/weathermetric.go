package models

type WeatherMetric struct {
	Temp     int `json:"temp"`
	Wind     int `json:"wind"`
	Humidity int `json:"humidity"`
}
