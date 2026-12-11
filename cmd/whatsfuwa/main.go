package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fuwanime/whatsfuwa/internal/app"
	waLog "github.com/polymorfa/hypermeow/util/log"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "update":
			if err := runUpdate(); err != nil {
				log.Fatal(err)
			}
			return
		case "version", "-v", "--version":
			printVersion()
			return
		case "help", "-h", "--help":
			printHelp()
			return
		case "media":
			if err := runMedia(os.Args[2:], false); err != nil {
				log.Fatal(err)
			}
			return
		case "media-preview":
			if err := runMedia(os.Args[2:], true); err != nil {
				log.Fatal(err)
			}
			return
		default:
			fmt.Fprintf(os.Stderr, "perintah tidak dikenal: %q\n\n", os.Args[1])
			printHelp()
			os.Exit(2)
		}
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func dataDirectory() (string, error) {
	return app.DefaultDataDirectory()
}

func run() error {
	dataDir, err := dataDirectory()
	if err != nil {
		return err
	}
	clientLog := waLog.Stdout("WhatsFuwa", "WARN", true)
	session, err := app.OpenSession(dataDir, clientLog)
	if err != nil {
		return err
	}
	defer session.Close()

	ctxSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := session.Client.Connect(ctxSignal); err != nil {
		return err
	}

	ui := app.NewUI(session.Client, session.Store)
	if err := ui.Run(ctxSignal); err != nil {
		return err
	}
	return session.Close()
}
