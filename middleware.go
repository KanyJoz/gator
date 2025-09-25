package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kanyjoz/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
		defer close()

		user, err := s.db.GetUser(ctx, s.Conf.CurrentUserName)
		if err != nil {
			return fmt.Errorf("failed to get current user from db: %w", err)
		}

		return handler(s, c, user)
	}
}
