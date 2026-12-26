package main

import (
	"context"
	"fmt"
	"github.com/orbucristian-wq/gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerAddFeeds(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		x := fmt.Errorf("usage: %s <name> <url>", cmd.name)
		return x
	}

	name := cmd.args[0]
	url := cmd.args[1]
	now := time.Now().UTC()

	feed, error1 := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})

	if error1 != nil {
		return error1
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed follow: %w", err)
	}

	fmt.Printf("Feed created: \n%+v\n", feed)
	fmt.Printf("Feed followed: %s by %s\n", feedFollow.FeedName, feedFollow.UserName)

	return nil

}

func handlerFeeds(s *state, cmd command) error {
	feeds, error0 := s.db.GetFeeds(context.Background())

	if error0 != nil {
		return error0
	}

	for i, _ := range feeds {
		fmt.Println(feeds[i].Name)
		fmt.Println(feeds[i].Url)
		fmt.Println(feeds[i].Name_2)

	}

	return nil

}
