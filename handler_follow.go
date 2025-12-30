package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <url>", cmd.Name)
	}
	ctx := context.Background()
	url := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(ctx, url)
	if err != nil {
		return fmt.Errorf("couldn't get the feed")
	}

	follow, err := s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})

	if err != nil {
		return fmt.Errorf("couldn't create a follow.")
	}

	fmt.Printf("%s is now following %s\n", user.Name, follow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedsFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("couldn't get the feeds followed by user %s: %w", user.Name, err)
	}

	fmt.Printf("This is all of the feeds followed by the user %s:\n", user.Name)
	for _, follows := range feedsFollows {
		fmt.Printf("  - %s\n", follows.FeedName)
	}
	return nil
}
