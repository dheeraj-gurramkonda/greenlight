package main

import (
	"context"
	"net/http"

	"greenlight.dheeraj.net/internal/models"
)

type contextKey string

const authenticatedUserContextKey = contextKey("authenticatedUser")

func (app *application) contextSetAuthenticatedUser(r *http.Request, user models.User) *http.Request {
	ctx := context.WithValue(r.Context(), authenticatedUserContextKey, user)
	return r.WithContext(ctx)
}

func (app *application) contextGetAuthenticatedUser(r *http.Request) (models.User, bool) {
	user, ok := r.Context().Value(authenticatedUserContextKey).(models.User)
	return user, ok
}
