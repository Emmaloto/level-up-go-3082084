package main

import (
	"flag"
	"log"
	"time"
)

var expectedFormat = "2006-01-02"

// parseTime validates and parses a given date string.
func parseTime(target string) time.Time {
	timeVal, err := time.Parse(expectedFormat, target)
	if err != nil {
		log.Fatal("Bad time")
	}
	return timeVal
}

// calcSleeps returns the number of sleeps until the target.
func calcSleeps(target time.Time) float64 {
	// Calculate the number of days

	duration := time.Until(target)
	return duration.Hours() / 24
}

func main() {
	bday := flag.String("bday", "2028-04-04", "Your next bday in YYYY-MM-DD format")
	flag.Parse()
	target := parseTime(*bday)
	log.Printf("You have %d sleeps until your birthday. Hurray!",
		int(calcSleeps(target)))
}
