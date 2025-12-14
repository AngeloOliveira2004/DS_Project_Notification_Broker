package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// --------------------
// Mock DB
// --------------------
type mockDB struct {
	getNotificationsFn   func(string) ([]map[string]interface{}, error)
	markSeenFn           func(string, string) error
	getPreferencesFn     func(string) (map[string]interface{}, error)
	updatePreferencesFn  func(string, map[string]interface{}) error
}

func (m *mockDB) GetNotifications(userID string) ([]map[string]interface{}, error) {
	return m.getNotificationsFn(userID)
}

func (m *mockDB) MarkNotificationSeen(userID, notifID string) error {
	return m.markSeenFn(userID, notifID)
}

func (m *mockDB) GetPreferences(userID string) (map[string]interface{}, error) {
	return m.getPreferencesFn(userID)
}

func (m *mockDB) UpdatePreferences(userID string, prefs map[string]interface{}) error {
	return m.updatePreferencesFn(userID, prefs)
}

func TestGetAllNotifications_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &mockDB{
		getNotificationsFn: func(userID string) ([]map[string]interface{}, error) {
			assert.Equal(t, "user123", userID)
			return []map[string]interface{}{
				{
					"id":         "n1",
					"type":       "order",
					"payload":    "Order shipped",
					"seen":       false,
					"hyperlink":  "/orders/1",
					"created_at": bytes.NewBufferString("2024-01-01"),
				},
			}, nil
		},
	}

	h := &Handlers{DB: db}

	r := gin.New()
	r.GET("/:user_id/notifications", h.GetAllNotifications)

	req, _ := http.NewRequest("GET", "/user123/notifications", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var res []Notification
	err := json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Len(t, res, 1)
	assert.Equal(t, "n1", res[0].ID)
	assert.False(t, res[0].Seen)
}

func TestGetAllNotifications_DBError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &mockDB{
		getNotificationsFn: func(string) ([]map[string]interface{}, error) {
			return nil, errors.New("db error")
		},
	}

	h := &Handlers{DB: db}

	r := gin.New()
	r.GET("/:user_id/notifications", h.GetAllNotifications)

	req, _ := http.NewRequest("GET", "/u1/notifications", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetUnseenNotifications(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &mockDB{
		getNotificationsFn: func(string) ([]map[string]interface{}, error) {
			return []map[string]interface{}{
				{"id": "1", "type": "a", "payload": "x", "seen": true, "hyperlink": ""},
				{"id": "2", "type": "b", "payload": "y", "seen": false, "hyperlink": ""},
			}, nil
		},
	}

	h := &Handlers{DB: db}

	r := gin.New()
	r.GET("/:user_id/notifications/unseen", h.GetUnseenNotifications)

	req, _ := http.NewRequest("GET", "/u1/notifications/unseen", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var res []Notification
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Len(t, res, 1)
	assert.Equal(t, "2", res[0].ID)
}

func TestMarkNotificationSeen_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &mockDB{
		markSeenFn: func(userID, notifID string) error {
			assert.Equal(t, "u1", userID)
			assert.Equal(t, "n1", notifID)
			return nil
		},
	}

	h := &Handlers{DB: db}

	r := gin.New()
	r.PATCH("/:user_id/notifications/:notification_id/seen", h.MarkNotificationSeen)

	req, _ := http.NewRequest("PATCH", "/u1/notifications/n1/seen", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUpdatePreferences_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := &mockDB{
		updatePreferencesFn: func(userID string, prefs map[string]interface{}) error {
			assert.Equal(t, "u1", userID)
			assert.Equal(t, true, prefs["email"])
			return nil
		},
	}

	h := &Handlers{DB: db}

	r := gin.New()
	r.PATCH("/:user_id/preferences", h.UpdatePreferences)

	body := `{"email": true}`
	req, _ := http.NewRequest("PATCH", "/u1/preferences", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
