package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"time"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	httpClient := http.Client{Timeout: 10 * time.Second}
	req, error0 := http.NewRequestWithContext(ctx, "GET", feedURL, nil)

	if error0 != nil {

		return nil, error0
	}

	req.Header.Set("User-Agent", "gator")

	resp, error1 := httpClient.Do(req)

	if error1 != nil {
		return nil, error1
	}

	defer resp.Body.Close()

	data, error2 := io.ReadAll(resp.Body)

	if error2 != nil {
		return nil, error2
	}

	rssFeed := RSSFeed{}

	error3 := xml.Unmarshal(data, &rssFeed)

	if error3 != nil {
		return nil, error3
	}

	rssFeed.Channel.Title = html.UnescapeString(rssFeed.Channel.Title)
	rssFeed.Channel.Description = html.UnescapeString(rssFeed.Channel.Description)
	for i, item := range rssFeed.Channel.Item {
		rssFeed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		rssFeed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	return &rssFeed, nil

}
