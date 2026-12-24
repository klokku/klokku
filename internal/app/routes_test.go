package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/klokku/klokku/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestRegisterRoutes_CurrentEventStart(t *testing.T) {
	router := mux.NewRouter()
	RegisterRoutes(router, &Dependencies{}, config.Application{})

	// Garmin watches cannot send PATCH requests, so PUT has to work as well.
	for _, method := range []string{http.MethodPatch, http.MethodPut} {
		var match mux.RouteMatch
		matched := router.Match(httptest.NewRequest(method, "/api/event/current/start", nil), &match)
		assert.True(t, matched && match.MatchErr == nil, method)
	}
}
