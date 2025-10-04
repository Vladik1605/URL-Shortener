package service

import (
	"URL-shortener/internal/models"
	"URL-shortener/internal/storage"
	"crypto/rand"
	"encoding/base64"
)

type Service struct {
	baseURL string
	storage storage.UrlStorage
}

func NewService(BaseUrl string, Stor storage.UrlStorage) *Service {
	return &Service{baseURL: BaseUrl, storage: Stor}
}

func (s *Service) Shorten(LongUrl string) (string, error) {
	short := generateRandomKey(8)
	err := s.storage.Save(short, LongUrl)
	if err != nil {
		return "", err
	}
	return s.baseURL + "/" + short, nil
}

func (s *Service) Expand(key string) (string, error) {
	return s.storage.Get(key)
}

func (s *Service) ExpandWitnTime(key string) (storage.NodeData, error) {
	return s.storage.GetWithTime(key)
}

func generateRandomKey(len int) string {
	b := make([]byte, len)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:len]
}

type UserService struct {
	UserStorage storage.UserStorage
}

func NewUserService(UserStor storage.UserStorage) *UserService {
	return &UserService{
		UserStorage: UserStor,
	}
}

func (u *UserService) SaveUser(user models.User) error {
	return u.UserStorage.Save(user)
}

func (u *UserService) FindByEmail(email string) (models.User, bool) {
	return u.UserStorage.FindByEmail(email)
}
