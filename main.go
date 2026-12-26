package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/orbucristian-wq/gator/internal/config"
	"log"
	"os"

	"github.com/orbucristian-wq/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	registeredCommand map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {

	result, bool0 := c.registeredCommand[cmd.name]

	if bool0 != true {
		x := fmt.Errorf("Cheie inexistenta")
		return x
	}

	x := result(s, cmd)
	return x

}

func (c *commands) register(a string, b func(*state, command) error) {
	c.registeredCommand[a] = b

}

func main() {
	val1, eroare0 := config.Read()

	if eroare0 != nil {
		log.Fatal(eroare0)
	}

	varX, eroare4 := sql.Open("postgres", val1.DBURL)

	if eroare4 != nil {
		log.Fatal(eroare4)
	}

	defer varX.Close()

	newVarX := database.New(varX)

	var val0 state

	val0.cfg = &val1
	val0.db = newVarX

	var val2 = commands{
		registeredCommand: make(map[string]func(*state, command) error),
	}

	val2.register("login", handlerLogin)
	val2.register("register", handlerRegister)
	val2.register("reset", handlerReset)
	val2.register("users", handlerUsers)
	val2.register("agg", handlerAgg)
	val2.register("addfeed", middlewareLoggedIn(handlerAddFeeds))
	val2.register("feeds", handlerFeeds)
	val2.register("follow", middlewareLoggedIn(handlerFollow))
	val2.register("following", middlewareLoggedIn(handlerFollowing))
	val2.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	val2.register("browse", middlewareLoggedIn(handlerBrowse))

	x := os.Args

	if len(x) == 1 {
		log.Fatal("Niciun argument")
	}

	input := command{
		x[1],
		x[2:],
	}

	eroare3 := val2.run(&val0, input)

	if eroare3 != nil {
		log.Fatal(eroare3)
	}
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}
