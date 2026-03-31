package commands

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yelkcubwerdna/gator/internal/config"
	"github.com/yelkcubwerdna/gator/internal/database"
	"github.com/yelkcubwerdna/gator/internal/rss"
)

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	NameToHandler map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	f, ok := c.NameToHandler[cmd.Name]

	if !ok {
		return fmt.Errorf("Command not found: %s", cmd.Name)
	}

	err := f(s, cmd)

	if err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}

	return nil
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.NameToHandler[name] = f
}

type State struct {
	Config *config.Config
	Db     *database.Queries
}

func HandlerLogin(s *State, cmd Command) error {
	if cmd.Args[0] == "" {
		return fmt.Errorf("No username argument provided\n")
	}

	username := cmd.Args[0]

	// Check if user exists
	_, err := s.Db.GetUser(context.Background(), username)
	if err != nil {
		fmt.Printf("User does not exist\n")
		os.Exit(1)
	}

	err = s.Config.SetUser(username)

	if err != nil {
		return fmt.Errorf("Error setting username: %v\n", err)
	}

	fmt.Printf("Username '%s' has been set.\n", username)

	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	// Make sure a name was passed thru arguments
	if cmd.Args[0] == "" {
		return fmt.Errorf("No name provided\n")
	}
	name := cmd.Args[0]

	// Register the new user
	dbUser, err := s.Db.CreateUser(context.Background(), database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: name})
	if err != nil {
		fmt.Printf("User already exists.\n")
		os.Exit(1)
	}

	// Set new user as the current user
	s.Config.SetUser(name)

	// Print confirmation
	fmt.Printf("User '%s' was created.\n", name)

	// Log user data
	fmt.Printf("user created: %+v\n", dbUser)

	return nil
}

func Reset(s *State, cmd Command) error {
	err := s.Db.ResetUsers(context.Background())

	if err != nil {
		fmt.Printf("Error reseting users: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("All users deleted.\n")

	return err
}

func HandlerGetUsers(s *State, cmd Command) error {
	dbUsers, err := s.Db.GetUsers(context.Background())
	if err != nil {
		fmt.Printf("Error retrieving users: %v\n", err)
		os.Exit(1)
	}

	for _, user := range dbUsers {
		userPrint := user.Name

		if userPrint == s.Config.Current_user_name {
			userPrint += " (current)"
		}

		fmt.Printf("* %s\n", userPrint)
	}

	return nil
}

func HandlerAgg(s *State, cmd Command) error {
	// Verify that an time_between_reqs argument was given
	if cmd.Args[0] == "" {
		fmt.Printf("Time Between Reqs argument required. [agg <time_between_reqs>]\n")
		os.Exit(1)
	}

	// Convert argument into named variable
	time_between_reqs := cmd.Args[0]

	// Print start message
	fmt.Printf("Collecting feeds every %v\n", time_between_reqs)

	// Convert duration string into a time.Duration value
	ticker_freq, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		fmt.Printf("Error parsing time between requests string: %v\n", err)
		os.Exit(1)
	}

	// Set up ticker
	ticker := time.NewTicker(ticker_freq)

	// Iterate
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}

	return nil
}

func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	if cmd.Args[0] == "" || cmd.Args[1] == "" {
		fmt.Printf("Missing arguments. [addFeed <feed name> <url>]\n")
		os.Exit(1)
	}

	feedName := cmd.Args[0]
	url := cmd.Args[1]
	timeIs := time.Now()

	userID := user.ID

	dbFeed, err := s.Db.AddFeed(context.Background(), database.AddFeedParams{ID: uuid.New(), CreatedAt: timeIs, UpdatedAt: timeIs, Name: feedName, Url: url, UserID: userID})
	if err != nil {
		fmt.Printf("Error adding feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Added Feed: %+v\n", dbFeed)

	_, err = s.Db.CreateFeedFollow(context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: timeIs,
			UpdatedAt: timeIs,
			UserID:    userID,
			FeedID:    dbFeed.ID,
		})

	if err != nil {
		fmt.Printf("Error creating feed follow: %v", err)
		os.Exit(1)
	}

	return nil
}

func HandlerFeeds(s *State, cmd Command) error {
	dbFeeds, err := s.Db.GetFeeds(context.Background())
	if err != nil {
		fmt.Printf("Error getting feeds: %v\n", err)
		os.Exit(1)
	}

	for _, feed := range dbFeeds {
		fmt.Printf("%v\n", feed.Name)
		fmt.Printf("- URL: %v\n", feed.Url)

		user, err := s.Db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			fmt.Printf("Error getting user's name from ID: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("- Created By: %v\n\n", user.Name)
	}

	return nil
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if cmd.Args[0] == "" {
		fmt.Printf("Missing argument. [follow <url>]\n")
		os.Exit(1)
	}

	url := cmd.Args[0]

	user_id := user.ID

	feed, err := s.Db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		fmt.Printf("Error getting feed_id: %v\n", err)
		os.Exit(1)
	}
	feed_id := feed.ID

	time_is := time.Now()

	feedFollow, err := s.Db.CreateFeedFollow(context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time_is,
			UpdatedAt: time_is,
			UserID:    user_id,
			FeedID:    feed_id,
		})
	if err != nil {
		fmt.Printf("Error creating feed follow: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Feed (%s) follow by %s.\n", feedFollow.FeedName, feedFollow.UserName)

	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {
	following, err := s.Db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		fmt.Printf("Error getting following: %v", err)
		os.Exit(1)
	}

	for _, follow := range following {
		fmt.Printf(" - %s\n", follow.FeedName)
	}

	return nil
}

func HandlerDeleteFeed(s *State, cmd Command, user database.User) error {
	// Make sure a feed was given
	if cmd.Args[0] == "" {
		fmt.Printf("No feed argument provided. [unfollow <feed_url>]\n")
		os.Exit(1)
	}
	feed_url := cmd.Args[0]
	feed, err := s.Db.GetFeedByUrl(context.Background(), feed_url)
	if err != nil {
		fmt.Printf("Error finding the feed: %v\n", err)
		os.Exit(1)
	}
	feed_id := feed.ID

	user_id := user.ID

	err = s.Db.DeleteFollow(context.Background(),
		database.DeleteFollowParams{
			UserID: user_id,
			FeedID: feed_id,
		})
	if err != nil {
		fmt.Printf("Error unfollowing: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%s has unfollowed %s\n", user.Name, feed.Name)

	return nil
}

func MiddlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		user, err := s.Db.GetUser(context.Background(), s.Config.Current_user_name)
		if err != nil {
			fmt.Printf("User does not exist. e: %v\n", err)
			os.Exit(1)
		}

		err = handler(s, cmd, user)
		if err != nil {
			fmt.Printf("Error with handler function. e: %v", err)
			os.Exit(1)
		}

		return nil
	}
}

func scrapeFeeds(s *State) {
	fmt.Println("Collecting...")
	// Get the next feed to fetch
	next_feed, err := s.Db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Printf("Error finding next feed: %v\n", err)
		os.Exit(1)
	}

	// Mark it as fetched by updating the "updated_at" and "last_fetched_at" time stamp
	fetch_feed, err := s.Db.MarkFeedFetched(context.Background(), next_feed.ID)
	if err != nil {
		fmt.Printf("Error updating feed timestamps: %v\n", err)
		os.Exit(1)
	}

	// Fetch the feed
	rss_feed, err := rss.FetchFeed(context.Background(), fetch_feed.Url)
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		os.Exit(1)
	}

	// Iterate over the posts and save the posts to the posts table
	for _, post := range rss_feed.Channel.Item {
		// Get Title
		title := post.Title

		// Get URL
		url := post.Link

		// Get description
		description := sql.NullString{
			String: post.Description,
			Valid:  post.Description != "",
		}

		// Get Published Date
		pub_date, err := parseTime(post.PubDate)
		if err != nil {
			fmt.Printf("Error parsing pub_date: %v \n", err)
			os.Exit(1)
		}
		pub_date_null := sql.NullTime{
			Time:  pub_date,
			Valid: !pub_date.IsZero(),
		}

		// Get feed id
		feed_id := fetch_feed.ID

		// Add to posts table
		dbPost, err := s.Db.CreatePost(context.Background(),
			database.CreatePostParams{
				ID:          uuid.New(),
				Title:       title,
				Url:         url,
				Description: description,
				PublishedAt: pub_date_null,
				FeedID:      feed_id,
			})

		if err != nil {
			if !strings.Contains(err.Error(), "23505") {
				fmt.Printf("Create Post Error: %v\n", err)
			} else {
				fmt.Printf(".")
			}
		} else {
			fmt.Printf("Successful creation of post: %+v\n", dbPost)
		}
	}
}

func parseTime(time_string string) (time.Time, error) {
	formats := []string{time.RFC1123Z, time.RFC1123, time.RFC3339}
	for _, format := range formats {
		t, err := time.Parse(format, time_string)
		if err == nil {
			return t, nil
		}
	}
	// handle the case where none matched
	return time.Time{}, fmt.Errorf("TimeDate Layout not found\n")
}

func HandlerBrowser(s *State, cmd Command, user database.User) error {
	limit, err := strconv.Atoi(cmd.Args[0])
	if err != nil {
		limit = 2
	}

	// Get Posts
	dbPosts, err := s.Db.GetPostsForUser(context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  int32(limit),
		},
	)
	if err != nil {
		fmt.Printf("Error fetching posts: %v\n", err)
		os.Exit(1)
	}

	// Print the number of specified posts
	for p := 0; p < len(dbPosts); p++ {
		fmt.Printf("%s\n", dbPosts[p].Title)
		fmt.Printf("%v\n", dbPosts[p].PublishedAt)
		fmt.Printf("%v\n", dbPosts[p].Url)
		fmt.Println()
	}

	return nil
}
