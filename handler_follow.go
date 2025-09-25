package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kanyjoz/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("follow command needs at least 1 argument")
	}

	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	url := cmd.Args[0]
	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to get feed by url: %w", err)
	}

	follow, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}

	fmt.Printf("%s feed was successfully followed by %s user\n", follow.FeedName, follow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	followings, err := s.db.GetFeedFollowsForUser(ctx, user.Name)
	if err != nil {
		return fmt.Errorf("failed to get follows for current user: %w", err)
	}

	if len(followings) == 0 {
		fmt.Println("no followings for the current user!")
		return nil
	}

	userName := followings[0].UserName
	fmt.Printf("%s follows:\n", userName)
	for _, following := range followings {
		fmt.Println(following.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("follow command needs at least 1 argument")
	}

	ctx, close := context.WithTimeout(context.Background(), 3*time.Second)
	defer close()

	url := cmd.Args[0]
	feed, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to get feed by url: %w", err)
	}

	err = s.db.UnfollowFeed(ctx, database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to unfollow: %w", err)
	}

	fmt.Println("Successfully unffolowed!")
	return nil
}
