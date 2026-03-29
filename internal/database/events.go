package database

import "database/sql"

type EventModel struct {
	DB *sql.DB
}

type Event struct {
	Id          int    `json:"id"`
	OwnerID     int    `json:"ownerId" binding:"required"`
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description" binding:"requied, min=10"`
	Date        string `json:"date" binding:"required, datetiem=2006-01-02"`
	Location    string `json:"location" binding:"required, min=3"`
}
