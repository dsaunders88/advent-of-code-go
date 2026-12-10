package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/dsaunders88/advent-of-code-2025/utils"
	"github.com/urfave/cli/v3"
)

var yearFlag = &cli.IntFlag{
	Name:    "year",
	Value:   2026,
	Aliases: []string{"y"},
	Usage:   "year directory to save files to",
}

var dayFlag = &cli.IntFlag{
	Name:    "day",
	Aliases: []string{"d"},
	Usage:   "directory for day's files",
}

func main() {
	cmd := &cli.Command{
		Name:                   "aoc",
		Usage:                  "Tool to scaffold files and solve puzzles for Advent of Code.",
		UseShortOptionHandling: true,
		Commands: []*cli.Command{
			{
				Name:    "scaffold",
				Aliases: []string{"ff"},
				Usage:   "Generate directory and templates for a day's puzzle.",
				Flags: []cli.Flag{
					yearFlag,
					dayFlag,
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					year := cmd.Int("year")
					day := cmd.Int("day")
					if day == 0 {
						log.Fatal("Need to specify day")
					}
					fmt.Printf("Scaffolding directory and templates for %d/%d'\n", year, day)
					err := utils.ScaffoldDayTemplates(year, day)
					if err != nil {
						log.Fatal(err)
					}

					return nil
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
