package handlers

import (
	"URL-shortener/internal/models"
	"URL-shortener/internal/service"
	"URL-shortener/internal/storage"

	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUrlStorage struct {
	mock.Mock
}

func (m *MockUrlStorage) Save(shortUrl, longUrl string) error {
	args := m.Called(shortUrl, longUrl)
	return args.Error(0)
}

func (m *MockUrlStorage) Get(shortUrl string) (string, error) {
	args := m.Called(shortUrl)
	return args.String(0), args.Error(1)
}

func (m *MockUrlStorage) GetWithTime(shortUrl string) (storage.NodeData, error) {
	args := m.Called(shortUrl)
	return args.Get(0).(storage.NodeData), args.Error(1)
}

func createTestHandlerShorten() (*Handler, *MockUrlStorage, *MockUserStorage) {
	mockUrlStorage := new(MockUrlStorage)
	mockUserStorage := new(MockUserStorage)

	mainService := service.NewService("http://localhost:8080/", mockUrlStorage)

	userService := &service.UserService{
		UserStorage: mockUserStorage,
	}

	handler := &Handler{
		service:     mainService,
		userService: userService,
	}

	return handler, mockUrlStorage, mockUserStorage
}

func TestShorten(t *testing.T) {
	handler, mockUrlStorage, mockUserStorage := createTestHandlerShorten()

	tests := []struct {
		name           string
		method         string
		setupAuth      func(*http.Request)
		setupMocks     func()
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, w *httptest.ResponseRecorder)
	}{
		{
			name:   "Successful shortening with session cookie",
			method: http.MethodPost,
			setupAuth: func(req *http.Request) {
				req.AddCookie(&http.Cookie{
					Name:  "RememberSession",
					Value: "user@example.com",
				})
			},
			setupMocks: func() {
				mockUrlStorage.On("Save", mock.Anything, "https://example.com").Return(nil)
			},
			requestBody:    models.ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response models.ShortenResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.NotEmpty(t, response.ShortenUrl)
				assert.Contains(t, response.ShortenUrl, "http://localhost:8080/")
			},
		},
		{
			name:   "Successful shortening with basic auth",
			method: http.MethodPost,
			setupAuth: func(req *http.Request) {
				req.SetBasicAuth("user@example.com", "password123")
			},
			setupMocks: func() {
				mockUserStorage.On("FindByEmail", "user@example.com").Return(models.User{
					Email:    "user@example.com",
					PassHash: "password123",
				}, true)
				mockUrlStorage.On("Save", mock.Anything, "https://example.com").Return(nil)
			},
			requestBody:    models.ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				cookies := w.Result().Cookies()
				assert.Len(t, cookies, 1)
				assert.Equal(t, "RememberSession", cookies[0].Name)
				assert.Equal(t, "user@example.com", cookies[0].Value)
			},
		},
		{
			name:   "Unauthorized - no auth provided",
			method: http.MethodPost,
			setupAuth: func(req *http.Request) {
			},
			setupMocks:     func() {},
			requestBody:    models.ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusUnauthorized,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Equal(t, `Basic realm="Shortener"`, w.Header().Get("WWW-Authenticate"))
			},
		},
		{
			name:   "Invalid basic auth credentials",
			method: http.MethodPost,
			setupAuth: func(req *http.Request) {
				req.SetBasicAuth("user@example.com", "wrongpassword")
			},
			setupMocks: func() {
				mockUserStorage.On("FindByEmail", "user@example.com").Return(models.User{
					Email:    "user@example.com",
					PassHash: "correctpassword",
				}, true)
			},
			requestBody:    models.ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusUnauthorized,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Equal(t, `Basic realm="Shortener"`, w.Header().Get("WWW-Authenticate"))
			},
		},

		{
			name:   "Storage error during shortening",
			method: http.MethodPost,
			setupAuth: func(req *http.Request) {
				req.AddCookie(&http.Cookie{
					Name:  "RememberSession",
					Value: "user@example.com",
				})
			},
			setupMocks: func() {
				mockUrlStorage.On("Save", mock.Anything, "https://example.com").Return(assert.AnError)
			},
			requestBody:    models.ShortenRequest{URL: "https://example.com"},
			expectedStatus: http.StatusInternalServerError,
			checkResponse:  func(t *testing.T, w *httptest.ResponseRecorder) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUrlStorage.ExpectedCalls = nil
			mockUserStorage.ExpectedCalls = nil

			tt.setupMocks()

			var body []byte
			if tt.requestBody != nil {
				switch v := tt.requestBody.(type) {
				case string:
					body = []byte(v) // Если это строка (например, invalid JSON)
				default:
					body, _ = json.Marshal(v) // Если это struct (например, ShortenRequest)
				}
			}

			req := httptest.NewRequest(tt.method, "/shorten", bytes.NewReader(body))
			w := httptest.NewRecorder()

			tt.setupAuth(req)

			handler.Shorten(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, w)
			}

			mockUrlStorage.AssertExpectations(t)
			mockUserStorage.AssertExpectations(t)
		})
	}
}
