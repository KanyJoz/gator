package main

import (
	"errors"
	"fmt"
	"time"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("agg needs at least 1 argument")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("passed in time duration is invalid format: %w", err)
	}

	err = scrapeFeeds(s)
	if err != nil {
		fmt.Printf("Error scraping feeds: %v\n", err)
	}

	ticker := time.NewTicker(timeBetweenReqs)
	defer ticker.Stop()

	for range ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Printf("Error scraping feeds: %v\n", err)
		}
	}

	return nil
}
