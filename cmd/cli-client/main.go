package main

import (
	"log"

	"github.com/sillkiw/go-torrent-client/internal/cli"
)

func main() {
	rootCmd := cli.NewRootCmd()

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
