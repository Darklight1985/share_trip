package domain

import (
	"fmt"
	"time"
)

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

func (t Trip) String() string {
	return fmt.Sprintf("Trip{ID: %s, Driver: %s, From: %s, To: %s, Departure: %s, Seats: %d, Status: %s, CreatedAt: %s}",
		t.ID, t.DriverId, t.FromPoint, t.ToPoint,
		t.DepartureTime.Format(time.RFC3339), t.Seats, t.Status,
		t.CreatedAt.Format(time.RFC3339))
}
