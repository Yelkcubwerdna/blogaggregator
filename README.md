# Requirements
* Postgres
* Go

## To install Gator
First, install Go if you haven't already. Go into the file directory for gator in your CLI. Type "go install" to install.

## Set Up
* Create a config file in your home directory "~/.gatorconfig.json" with the follwing content: `{"db_url": "postgres://example"}`
* You'll need to replace "postgres://example" with your postgres connection string.
* You'll need to set up Postgres and populate the DB before running Gator

## Commands
* register: Creates a user
* login: Sets a registered user as the active user
* reset: Deletes all users and
* users: Returns a list of all users
* agg: [Time String: "1m0s", for example] Aggregates posts from your feeds at the frequency specified.
* addfeed: [name rss-url] Adds a feed to your feed table to be aggregator.
* feeds: Lists all the followed feeds.
* following: Lists all the feeds the current user is following.
* unfollow: [feed-url] Unfollows a feed for a user so it will no longer be aggregated. Deletes all posts related to feed.
* browse: Browse the collected posts collected from agg.
