package api

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	h := &Handlers{DB: &mockDB{}}

	RegisterRoutes(r, h)

	routes := r.Routes()

	found := false
	for _, rt := range routes {
		if rt.Method == "GET" && rt.Path == "/:user_id/notifications" {
			found = true
			break
		}
	}

	assert.True(t, found, "GET /:user_id/notifications should be registered")
}
