// Command diana-read is read.py: it runs the static data importers of
// the titles that serve --game. Title packages are linked in elsewhere (a
// blank-import file); this file only uses the reader registry.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/PolarisPyra/diana/internal/config"
	"github.com/PolarisPyra/diana/internal/db"
	"github.com/PolarisPyra/diana/internal/logging"
	"github.com/PolarisPyra/diana/internal/server"
	"github.com/PolarisPyra/diana/internal/store"
	"github.com/PolarisPyra/diana/internal/title"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(argv []string) int {
	fs := flag.NewFlagSet("diana-read", flag.ContinueOnError)
	game := fs.String("game", "", "The game we are importing.")
	version := fs.Int("version", 0, "The game version we are importing.")
	bin := fs.String("binfolder", "", "Folder containing A000 base data")
	opt := fs.String("optfolder", "", "Folder containing Option data folders")
	cfgDir := fs.String("config", "config", "Folder containing the core configuration for importing to DB. Defaults to 'config'.")
	extra := fs.String("extra", "", "Any extra data that a reader might require.")
	if err := fs.Parse(argv); err != nil {
		return 2
	}
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	var missing []string
	for _, n := range []string{"game", "version"} {
		if !seen[n] {
			missing = append(missing, "--"+n)
		}
	}
	if len(missing) > 0 {
		fs.Usage()
		fmt.Fprintf(os.Stderr, "diana-read: error: the following arguments are required: %s\n", strings.Join(missing, ", "))
		return 2
	}

	cfg, err := config.LoadCore(*cfgDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	lv := logging.Info
	if cfg.Server.IsDevelop() {
		lv = logging.Debug
	}
	log := logging.New(cfg.Server.LogDir(), "reader", "Reader", lv)

	if !seen["binfolder"] && !seen["optfolder"] {
		log.Errorf("Must specify either bin or opt directory")
		fs.Usage()
		return 1
	}
	trim := func(s string) string {
		if strings.HasSuffix(s, "\\") || strings.HasSuffix(s, "/") {
			return s[:len(s)-1]
		}
		return s
	}
	args := title.ReaderArgs{Version: *version, Extra: *extra}
	if seen["binfolder"] {
		args.BinDir = trim(*bin)
	}
	if seen["optfolder"] {
		args.OptDir = trim(*opt)
	}

	log.Infof("Starting importer...")

	ctx := context.Background()
	readers := title.ReadersFor(*game)
	if len(readers) > 0 {
		dbLog := logging.New(cfg.Server.LogDir(), "db", "Database", cfg.Database.Loglevel())
		database, err := db.Open(ctx, server.OptionsFrom(cfg), dbLog)
		if err != nil {
			log.Errorf("Failed to connect to the database: %v", err)
			return 1
		}
		defer database.Close()
		env := &title.Env{Core: cfg, CfgDir: *cfgDir, DB: database, Data: store.New(database, cfg)}
		for _, fn := range readers {
			if err := fn(ctx, env, log, args); err != nil {
				log.Errorf("%v", err)
				return 1
			}
		}
	}

	log.Infof("Done")
	return 0
}
