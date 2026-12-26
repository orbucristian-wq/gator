package main

import (
	"context"
	"fmt"
	"github.com/orbucristian-wq/gator/internal/database"
	"strconv"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) == 1 {
		parsedLimit, err := strconv.Atoi(cmd.args[0])
		if err != nil || parsedLimit <= 0 {
			return fmt.Errorf("invalid limit: %s", cmd.args[0])
		}
		limit = parsedLimit
	} else if len(cmd.args) > 1 {
		return fmt.Errorf("usage: %s [limit]", cmd.name)
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts for user: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	fmt.Printf("Found %d posts for user %s:\n", len(posts), user.Name)
	for _, post := range posts {
		pubDate := "unknown date"
		if post.PublishedAt.Valid {
			pubDate = post.PublishedAt.Time.Format("Mon Jan 2 2006 15:04")
		}
		fmt.Printf("%s from %s\n", pubDate, post.FeedName)
		fmt.Printf("--- %s ---\n", post.Title)
		if post.Description.Valid {
			fmt.Printf("    %s\n", post.Description.String)
		}
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Println("=====================================")
	}

	return nil
}
