package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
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

func FetchFeed(ctx context.Context, feedUrl string) (*RSSFeed, error) {
	var reader io.Reader
	req, err := http.NewRequestWithContext(ctx, "GET", feedUrl, reader)
	if err != nil {
		fmt.Printf("Error forming request: %v\n", err)
		os.Exit(1)
	}
	req.Header.Set("User-Agent", "gator")

	cli := new(http.Client)
	res, err := cli.Do(req)
	if err != nil {
		fmt.Printf("Error getting feed: %v\n", err)
		os.Exit(1)
	}
	defer res.Body.Close()

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		os.Exit(1)
	}

	xmlData := new(RSSFeed)
	err = xml.Unmarshal(dat, xmlData)
	if err != nil {
		fmt.Printf("Error unmarshaling data: %v\n", err)
		fmt.Printf("Raw response:\n%s\n", string(dat))
		os.Exit(1)
	}

	xmlData.Channel.Title = html.UnescapeString(xmlData.Channel.Title)
	xmlData.Channel.Description = html.UnescapeString(xmlData.Channel.Description)

	for i, item := range xmlData.Channel.Item {
		xmlData.Channel.Item[i].Title = html.UnescapeString(item.Title)
		xmlData.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	return xmlData, nil
}
