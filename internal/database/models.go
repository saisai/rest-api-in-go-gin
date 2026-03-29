package database

import "database/sql"

type Models struct {
	Users     UserModel
	Events    EventModel
	Attendess AttendeeModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Users:     UserModel{DB: db},
		Events:    EventModel{DB: db},
		Attendess: AttendeeModel{DB: db},
	}
}
