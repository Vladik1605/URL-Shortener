package handlers

import (
	"URL-shortener/internal/models"
	"URL-shortener/internal/service"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserStorage struct {
	mock.Mock
}

func (m *MockUserStorage) FindByEmail(email string) (models.User, bool) {
	args := m.Called(email)
	return args.Get(0).(models.User), args.Bool(1) //Чтобы вернуть зарнее заданные значения
}

func (m *MockUserStorage) Save(user models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func createTestHandler() (*Handler, *MockUserStorage) {
	mockStorage := new(MockUserStorage)

	userService := &service.UserService{
		UserStorage: mockStorage,
	}

	mainService := &service.Service{}

	handler := &Handler{
		service:     mainService,
		userService: userService,
	}

	return handler, mockStorage
}

func TestLoginHandler(t *testing.T) {
	handler, mockStorage := createTestHandler()

	tests := []struct {
		name           string
		request        models.LoginRequest
		mockSetup      func()
		expectedStatus int
		checkRedirect  bool
	}{
		{
			name: "Successful login without remember",
			request: models.LoginRequest{
				Email:    "test@example.com",
				Password: "correctpassword",
				Remember: false,
			},
			mockSetup: func() {
				mockStorage.On("FindByEmail", "test@example.com").Return(models.User{
					Email:    "test@example.com",
					PassHash: "correctpassword",
				}, true)
			},
			expectedStatus: http.StatusPermanentRedirect,
		},

		{
			name: "Successful login with remember",
			request: models.LoginRequest{
				Email:    "test@example.com",
				Password: "correctpassword",
				Remember: true,
			},
			mockSetup: func() {
				mockStorage.On("FindByEmail", "test@example.com").Return(models.User{
					Email:    "test@example.com",
					PassHash: "correctpassword",
				}, true)

			},
			expectedStatus: http.StatusPermanentRedirect,
			checkRedirect:  true,
		},
		{
			name: "User not found",
			request: models.LoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password",
			},
			mockSetup: func() {
				mockStorage.On("FindByEmail", "nonexistent@example.com").Return(models.User{}, false)
			},
			expectedStatus: http.StatusUnauthorized,
			checkRedirect:  false,
		},
		// {
		// 	name: "Incorrect password",
		// 	request: models.LoginRequest{
		// 		Email:    "test@example.com",
		// 		Password: "wrongpassword",
		// 	},
		// 	mockSetup: func() {
		// 		mockUserService.On("FindByEmail", "test@example.com").Return(testUser, true)
		// 	},
		// 	expectedStatus: http.StatusUnauthorized,
		// 	checkRedirect:  false,
		// },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настраиваем моки
			tt.mockSetup()

			body, _ := json.Marshal(tt.request)
			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.LoginHander(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkRedirect {
				assert.Contains(t, w.Header().Get("Location"), "/")

				cookies := w.Result().Cookies()
				assert.Len(t, cookies, 1)
				assert.Equal(t, "RememberSession", cookies[0].Name)
				assert.Equal(t, tt.request.Email, cookies[0].Value)

				if tt.request.Remember {
					assert.Greater(t, cookies[0].MaxAge, 0)
				} else {
					assert.Equal(t, 0, cookies[0].MaxAge)
				}
			}

			mockStorage.ExpectedCalls = nil
		})
	}
}

func TestRegisterHandler(t *testing.T) {
	handler, mockStorage := createTestHandler()

	tests := []struct {
		name           string
		request        models.RegisterRequest
		mockSetup      func()
		expectedStatus int
	}{
		{
			name: "Successful registration",
			request: models.RegisterRequest{
				Email:           "test@example.com",
				Password:        "password123",
				ConfirmPassword: "password123",
			},
			mockSetup: func() {
				mockStorage.On("FindByEmail", "test@example.com").Return(models.User{
					Email:    "test@example.com",
					PassHash: "password123",
				}, false)
				mockStorage.On("Save", mock.AnythingOfType("models.User")).Return(nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Invalid email",
			request: models.RegisterRequest{
				Email:           "invalid-email",
				Password:        "password123",
				ConfirmPassword: "password123",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Passwords don't match",
			request: models.RegisterRequest{
				Email:           "test@example.com",
				Password:        "password123",
				ConfirmPassword: "different",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "User already exists",
			request: models.RegisterRequest{
				Email:           "existing@example.com",
				Password:        "password123",
				ConfirmPassword: "password123",
			},
			mockSetup: func() {
				mockStorage.On("FindByEmail", "existing@example.com").Return(models.User{Email: "existing@example.com"}, true)
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			body, _ := json.Marshal(tt.request)
			req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.RegisterHander(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusCreated {
				cookies := w.Result().Cookies()
				assert.Len(t, cookies, 1)
				assert.Equal(t, "RememberSession", cookies[0].Name)
				assert.Equal(t, tt.request.Email, cookies[0].Value)
			}

			mockStorage.ExpectedCalls = nil
		})
	}
}
