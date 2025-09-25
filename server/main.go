package main

import (
	"flag"
	"net"
	"os"
	"strings"
	"time"

	"ghnntp/gh"
	"ghnntp/handler"
	"ghnntp/nntp"
	"ghnntp/storage"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	storeFile := flag.String("store", "store.json", "Path to the store file")
	repoList := flag.String("repos", "abrochard/ghnntp", "Comma separated list of repo names to watch for")

	flag.Parse()

	logger := log.Output(zerolog.ConsoleWriter{Out: os.Stdout, NoColor: true})
	zerolog.SetGlobalLevel(zerolog.DebugLevel)

	logger.Info().Str("storeFile", *storeFile).Str("repoList", *repoList).Msg("Starting")

	store := storage.New(*storeFile)

	repos := strings.Split(*repoList, ",")

	handler := &handler.Handler{
		RepoNames: repos,
		Logger:    logger,
		Storage:   store,
		GithubClient: &gh.Client{
			Logger: logger,
		},
	}
	handler.Init()

	store.Clean()

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		for {
			select {
			case <-ticker.C:
				store.Clean()
				logger.Debug().Msg("Cleaned up storage")
			}
		}
	}()

	a, err := net.ResolveTCPAddr("tcp", ":1119")
	if err != nil {
		panic(err)
	}

	l, err := net.ListenTCP("tcp", a)
	if err != nil {
		panic(err)
	}
	defer l.Close()

	server := nntp.Server{
		Logger:  logger,
		Backend: handler,
	}
	server.Init()

	logger.Info().Msg("Ready")

	for {
		c, err := l.AcceptTCP()
		if err != nil {
			panic(err)
		}

		go server.Process(c)
	}
}
