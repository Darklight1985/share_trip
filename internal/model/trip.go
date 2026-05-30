package model

import "time"

type Trip struct {
	ID            string    `json:"id"`
	DriverId      string    `json:"driver_id"`
	FromPoint     string    `json:"from_point"`
	ToPoint       string    `json:"to_point"`
	DepartureTime time.Time `json:"departure_time"`
	Seats         int       `json:"seats"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateTripReq struct {
	Id        string `json:"id"`
	DriverId  string `json:"driver_id"`
	FromPoint string `json:"from_point"`
	ToPoint   string `json:"to_point"`
	Seats     int    `json:"seats"`
}
