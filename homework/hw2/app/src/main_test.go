package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionEndpoint(t *testing.T) {
	version := "version-123"
	t.Setenv("APP_VERSION", version)
	cfg, _ = NewConfig()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	newPublicHandler().ServeHTTP(res, req)
	require.Equal(t, http.StatusOK, res.Code)

	var body map[string]string
	err := json.NewDecoder(res.Body).Decode(&body)
	require.Nil(t, err)

	assert.Equal(t, version, body["version"])
}

func TestLiveEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/live", nil)
	res := httptest.NewRecorder()

	newPublicHandler().ServeHTTP(res, req)

	assert.Equal(t, http.StatusOK, res.Code)
}

func TestMessageEndpoint(t *testing.T) {
	reqMessage := httptest.NewRequest(http.MethodGet, "/message", nil)
	reqFlagTrue := httptest.NewRequest(http.MethodGet, "/admin/feature?enabled=true", nil)
	reqFlagFalse := httptest.NewRequest(http.MethodGet, "/admin/feature?enabled=false", nil)

	publicHandler := newPublicHandler()
	adminHandler := newAdminHandler()

	oldGreeting := "old-greeting"
	newGreeting := "new-greeting"

	t.Run("default greeting", func(t *testing.T) {
		res := httptest.NewRecorder()
		publicHandler.ServeHTTP(res, reqMessage)
		require.Equal(t, http.StatusOK, res.Code)

		body, err := io.ReadAll(res.Body)
		require.Nil(t, err)

		greeting := string(body)
		assert.Equal(t, oldGreeting, greeting)
	})

	t.Run("new greeting", func(t *testing.T) {
		resFlagTrue := httptest.NewRecorder()
		adminHandler.ServeHTTP(resFlagTrue, reqFlagTrue)
		require.Equal(t, http.StatusOK, resFlagTrue.Code)

		res := httptest.NewRecorder()
		publicHandler.ServeHTTP(res, reqMessage)
		require.Equal(t, http.StatusOK, res.Code)

		body, err := io.ReadAll(res.Body)
		require.Nil(t, err)

		greeting := string(body)
		assert.Equal(t, newGreeting, greeting)
	})

	t.Run("old greeting after new one", func(t *testing.T) {
		resFlagTrue := httptest.NewRecorder()
		adminHandler.ServeHTTP(resFlagTrue, reqFlagTrue)
		require.Equal(t, http.StatusOK, resFlagTrue.Code)

		resFlagFalse := httptest.NewRecorder()
		adminHandler.ServeHTTP(resFlagFalse, reqFlagFalse)
		require.Equal(t, http.StatusOK, resFlagFalse.Code)

		res := httptest.NewRecorder()
		publicHandler.ServeHTTP(res, reqMessage)
		require.Equal(t, http.StatusOK, res.Code)

		body, err := io.ReadAll(res.Body)
		require.Nil(t, err)

		greeting := string(body)

		assert.Equal(t, oldGreeting, greeting)
	})

	t.Run("unknown flag", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/feature?unknown=true", nil)
		res := httptest.NewRecorder()

		adminHandler.ServeHTTP(res, req)

		assert.Equal(t, http.StatusNotFound, res.Code)
	})

	t.Run("unknown value", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/feature?enabled=maybe", nil)
		res := httptest.NewRecorder()

		adminHandler.ServeHTTP(res, req)

		assert.Equal(t, http.StatusNotFound, res.Code)
	})

	t.Run("empty value", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/feature?enabled=", nil)
		res := httptest.NewRecorder()

		adminHandler.ServeHTTP(res, req)

		assert.Equal(t, http.StatusNotFound, res.Code)
	})
}
