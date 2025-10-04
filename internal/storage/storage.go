package storage

import "URL-shortener/internal/models"

type UrlStorage interface {
	Save(ShortUrl, LongUrl string) error
	Get(ShorUrl string) (string, error)
	GetWithTime(ShorUrl string) (NodeData, error)
}

type UserStorage interface {
	Save(user models.User) error
	FindByEmail(email string) (models.User, bool)
}
