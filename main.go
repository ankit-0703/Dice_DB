package main

import (
	"flag"
	"log"
	"github.com/dicedb/dice/config"
	"github.com/Dice_DB/Dice/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "Host", "0.0.0.0", "Host for the dice Server")
	flag.IntVar(&config.Port, "Port", 7973, "Port for the dice server")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Println("rolling the dice ")
	server.RunsyncTCPServer
}
