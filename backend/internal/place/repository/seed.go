package repository

import (
	"dianzhu/backend/internal/place/model"
	"dianzhu/backend/internal/seeddata"
)

func DefaultSeedPlaces() []model.Place {
	return seeddata.DefaultPlaces()
}
