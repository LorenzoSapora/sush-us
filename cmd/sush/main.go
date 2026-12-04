// Command sush builds https://sush.us.
//
//	sush build [-drafts] [-offline] [-out public]
//	sush serve [-addr :8080] [-drafts] [-online]
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/LorenzoSapora/sush-us/internal/site"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("sush: ")

	cmd := "build"
	args := os.Args[1:]
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}

	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	opts := site.Options{Root: "."}
	fs.StringVar(&opts.Root, "root", ".", "repository root")
	fs.StringVar(&opts.Out, "out", "public", "output directory (relative to root)")
	fs.BoolVar(&opts.Drafts, "drafts", false, "include draft posts")

	switch cmd {
	case "build":
		fs.BoolVar(&opts.Offline, "offline", false, "skip network calls, use cached GitHub data")
		fs.Parse(args)
		stats, err := site.Build(opts)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("built %d pages, %d files in %s", stats.Pages, stats.Files, stats.Took)
	case "serve":
		addr := fs.String("addr", "localhost:8080", "listen address")
		online := fs.Bool("online", false, "fetch fresh GitHub data on the first build")
		fs.Parse(args)
		opts.Offline = !*online
		if err := site.Serve(opts, *addr); err != nil {
			log.Fatal(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "usage: sush [build|serve] [flags]\n")
		os.Exit(2)
	}
}
