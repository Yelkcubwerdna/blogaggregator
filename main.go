package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/yelkcubwerdna/gator/internal/commands"
	"github.com/yelkcubwerdna/gator/internal/config"
	"github.com/yelkcubwerdna/gator/internal/database"

	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		os.Exit(1)
	}

	st := commands.State{}
	st.Config = &cfg

	cmds := commands.Commands{}
	cmds.NameToHandler = make(map[string]func(*commands.State, commands.Command) error)

	// Connect to database
	db, err := sql.Open("postgres", st.Config.Db_url)
	if err != nil {
		fmt.Printf("Error connecting to database: %v", err)
		os.Exit(1)
	}

	dbQueries := database.New(db)
	st.Db = dbQueries

	// Register commands
	cmds.Register("login", commands.HandlerLogin)
	cmds.Register("register", commands.HandlerRegister)
	cmds.Register("reset", commands.Reset)
	cmds.Register("users", commands.HandlerGetUsers)
	cmds.Register("agg", commands.HandlerAgg)
	cmds.Register("addfeed", commands.MiddlewareLoggedIn(commands.HandlerAddFeed))
	cmds.Register("feeds", commands.HandlerFeeds)
	cmds.Register("follow", commands.MiddlewareLoggedIn(commands.HandlerFollow))
	cmds.Register("following", commands.MiddlewareLoggedIn(commands.HandlerFollowing))
	cmds.Register("unfollow", commands.MiddlewareLoggedIn(commands.HandlerDeleteFeed))
	cmds.Register("browse", commands.MiddlewareLoggedIn(commands.HandlerBrowser))

	args := os.Args

	if len(args) < 2 {
		fmt.Printf("Requires a command\n")
		os.Exit(1)
	}

	cmdName := args[1]
	cmdArgs := make([]string, 2)

	for i := 2; i < len(args); i++ {
		cmdArgs[i-2] = args[i]
	}

	cmd := commands.Command{
		Name: cmdName,
		Args: cmdArgs,
	}

	err = cmds.Run(&st, cmd)

	if err != nil {
		fmt.Printf("Error running command: %v", err)
	}
}
