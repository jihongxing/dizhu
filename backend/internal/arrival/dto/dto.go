package dto

import "time"

type ArrivalCheckRequest struct {
	Latitude          float64   `json:"lat"`
	Longitude         float64   `json:"lng"`
	Accuracy          float64   `json:"accuracy"`
	DeviceFingerprint string    `json:"device_fingerprint"`
	Timestamp         time.Time `json:"timestamp"`
}
