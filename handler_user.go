package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kanyjoz/gator/internal/database"
)

// Table: users
func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("login needs at least 1 argument")
	}

	username := cmd.Args[0]

	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	usr, err := s.db.GetUser(ctx, username)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("user '%s' not found", username)
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	err = s.Conf.SetUser(usr.Name)
	if err != nil {
		return fmt.Errorf("error when setting username to config: %w", err)
	}

	fmt.Printf("Username: %s has been successfully set to the config\n", usr.Name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("register needs at least 1 argument")
	}
	newUsername := cmd.Args[0]

	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	usr, err := s.db.CreateUser(ctx, database.CreateUserParams{
		ID:        uuid.New(),
		Name:      newUsername,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("user '%s' already exists", newUsername)
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	err = s.Conf.SetUser(usr.Name)
	if err != nil {
		return fmt.Errorf("error when setting username to config: %w", err)
	}

	fmt.Printf("User was registered successfully! ID: %s, Name: %s\n", usr.ID, usr.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	err := s.db.DeleteUsers(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete users: %w", err)
	}

	fmt.Println("Successfully reset users!")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("faield to get users: %w", err)
	}

	for _, user := range users {
		isCurrent := user.Name == s.Conf.CurrentUserName
		if isCurrent {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}
