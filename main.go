package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

var (
	Token     = flag.String("t", "", "Bot Token")
	GuildID   = flag.String("g", "", "Guild ID")
	ChannelID = flag.String("c", "", "Channel ID")
)

func main() {
	flag.Parse()

	if *Token == "" {
		log.Fatal("You must provide a bot token.")
	}

	if *GuildID == "" {
		log.Fatal("You must provide a guild ID.")
	}

	if *ChannelID == "" {
		log.Fatal("You must provide a channel ID.")
	}

	go StartBot(*Token, *GuildID, *ChannelID)

	// Wait here until CTRL-C or other term signal is received.
	fmt.Println("Bot is now running.  Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
	<-sc

}
