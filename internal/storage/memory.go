package storage

import (
	"URL-shortener/internal/models"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

type UrlMemory struct {
	Mu   sync.RWMutex
	data map[string]NodeData
}

type NodeData struct {
	LongUrl string
	Time    string
}

func NewUrlMamory() *UrlMemory {
	return &UrlMemory{
		data: make(map[string]NodeData),
	}
}

func (s *UrlMemory) Save(ShortUrl, LongUrl string) error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	current := time.Now()
	node := NodeData{LongUrl: LongUrl, Time: current.Format(time.RFC1123)}
	s.data[ShortUrl] = node
	return nil
}

func (s *UrlMemory) Get(ShorUrl string) (string, error) {
	ErrNotFound := errors.New("Такого адреса тут нет!")
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	if Resp, exist := s.data[ShorUrl]; exist {
		return Resp.LongUrl, nil
	}
	return "", ErrNotFound
}

func (s *UrlMemory) GetWithTime(ShorUrl string) (NodeData, error) {
	ErrNotFound := errors.New("Такого адреса тут нет!")
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	if Resp, exist := s.data[ShorUrl]; exist {
		return Resp, nil
	}
	return NodeData{}, ErrNotFound
}

//ХРАНИЛИЩЕ ДЛЯ ПОЛЬЗОВАТЕЛЕЙ

type Users struct {
	filepath string
	users    map[string]models.User
}

func (u *Users) Save(user models.User) error {
	u.users[user.Email] = user

	//Сохранение в файл

	UserSlice := make([]models.User, 0)
	for _, us := range u.users {
		UserSlice = append(UserSlice, us)
	}

	UserMarsh, err := json.MarshalIndent(UserSlice, "", " ")
	if err != nil {
		return err
	}

	os.WriteFile(u.filepath, UserMarsh, 0644)
	return nil
}

func (u *Users) Load() error {

	data, err := os.Open(u.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer data.Close()

	fileInfo, err := data.Stat()
	if err != nil {
		return err
	}
	if fileInfo.Size() == 0 {
		return nil
	}

	users := make([]models.User, 0)
	if err = json.NewDecoder(data).Decode(&users); err != nil {
		return err
	}

	for _, key := range users {
		u.users[key.Email] = key
	}
	return nil
}

func (u *Users) FindByEmail(email string) (models.User, bool) {
	ans, exist := u.users[email]
	return ans, exist
}

func NewUserStorage() *Users {
	return &Users{
		filepath: "UserStorage.json",
		users:    make(map[string]models.User),
	}
}
