package main

import (
	"log"
	"time"

	"github.com/alecthomas/kong"
	"github.com/aphilas/periodicnotes/config"
	"github.com/aphilas/periodicnotes/note"
)

type CLI struct {
	Daily     DailyCmd     `cmd:"" aliases:"d" help:"Open today's daily note"`
	Weekly    WeeklyCmd    `cmd:"" aliases:"w" help:"Open this week's note"`
	Monthly   MonthlyCmd   `cmd:"" aliases:"m" help:"Open this month's note"`
	Quarterly QuarterlyCmd `cmd:"" aliases:"q" help:"Open this quarter's note"`
	Yearly    YearlyCmd    `cmd:"" aliases:"y" help:"Open this year's note"`
}

type DailyCmd struct{}
type WeeklyCmd struct{}
type MonthlyCmd struct{}
type QuarterlyCmd struct{}
type YearlyCmd struct{}

func (c *DailyCmd) Run(cfg *config.Config) error {
	return note.Open(cfg.VaultPath, cfg.DailyPath, cfg.Editor, time.Now())
}

func (c *WeeklyCmd) Run(cfg *config.Config) error {
	return note.Open(cfg.VaultPath, cfg.WeeklyPath, cfg.Editor, time.Now())
}

func (c *MonthlyCmd) Run(cfg *config.Config) error {
	return note.Open(cfg.VaultPath, cfg.MonthlyPath, cfg.Editor, time.Now())
}

func (c *QuarterlyCmd) Run(cfg *config.Config) error {
	return note.Open(cfg.VaultPath, cfg.QuarterlyPath, cfg.Editor, time.Now())
}

func (c *YearlyCmd) Run(cfg *config.Config) error {
	return note.Open(cfg.VaultPath, cfg.YearlyPath, cfg.Editor, time.Now())
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("periodicnotes"),
		kong.Description("Create and open periodic notes for Obsidian"),
	)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	err = ctx.Run(cfg)
	ctx.FatalIfErrorf(err)
}
