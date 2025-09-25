package main

import (
	"database/sql"

	"github.com/kanyjoz/gator/internal/config"
	"github.com/kanyjoz/gator/internal/database"
)

type state struct {
	Conf    *config.Config
	db      *database.Queries
	innerDb *sql.DB
}

func initState() (*state, error) {
	// Config
	conf, err := config.Read()
	if err != nil {
		return nil, err
	}

	// Db Connection
	db, err := sql.Open("postgres", conf.DbUrl)
	if err != nil {
		return nil, err
	}
	dbQueries := database.New(db)

	return &state{
		Conf:    conf,
		db:      dbQueries,
		innerDb: db,
	}, nil
}
