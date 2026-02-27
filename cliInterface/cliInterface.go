package cliInterface

import "flag"

func GetInputFlags() (int, string) {
	port := flag.Int("port", 8080, "Port to run proxy on")
	origin := flag.String("origin", "", "Origin server URL")

	flag.Parse()

	if *origin == "" {
		panic("origin is required")
	}

	return *port, *origin
}
