package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Album struct {
	ID           primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	AlbumID      string             `json:"album_id" bson:"album_id" binding:"required"`
	AlbumName    string             `json:"album_name" bson:"album_name" binding:"required"`
	ArtistName   string             `json:"artist_name" bson:"artist_name" binding:"required"`
	DateLaunched string             `json:"date_launched" bson:"date_launched" binding:"required"`
	DateAltered  string             `json:"date_altered" bson:"date_altered"`
	Songs        []string           `json:"-" bson:"songs" binding:"required"`
}

type AlbumDTO struct {
	AlbumID      string   `json:"album_id" bson:"album_id" binding:"required"`
	AlbumName    string   `json:"album_name" bson:"album_name" binding:"required"`
	ArtistName   string   `json:"artist_name" bson:"artist_name" binding:"required"`
	DateLaunched string   `json:"date_launched" bson:"date_launched" binding:"required"`
	Songs        []string `json:"songs" bson:"songs" binding:"required"`
}

func (album AlbumDTO) ToAlbum() Album {
	return Album{
		AlbumID:      album.AlbumID,
		AlbumName:    album.AlbumName,
		ArtistName:   album.ArtistName,
		DateAltered:  time.Now().Format("02-01-06 15:04:05"),
		DateLaunched: album.DateLaunched,
		Songs:        album.Songs,
	}
}
