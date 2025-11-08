package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Music struct {
	ID       primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Title    string             `json:"title"`
	Artist   string             `json:"artist"`
	Album    string             `json:"album"`
	Genre    string             `json:"genre"`
	Year     int                `json:"year"`
	Length   int                `json:"length"` // Length in seconds
	Played   bool               `json:"played"`
	Likes    int                `json:"likes"`
	Dislikes int                `json:"dislikes"`
	Path     string             `json:"path"`
}

type Artist struct {
	ID      primitive.ObjectID `json:"_id,omitempty"`
	Name    string             `json:"name"`
	Genre   string             `json:"genre"`
	Country string             `json:"country"`
	Avatar  string             `json:"avatar"`
}
