package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/AbiPasundan/tikitiki/internal/app"
	"github.com/AbiPasundan/tikitiki/internal/config"
	"github.com/AbiPasundan/tikitiki/internal/content"
	"github.com/AbiPasundan/tikitiki/internal/storage"
	"github.com/AbiPasundan/tikitiki/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var (
		flagLang  string
		flagTime  int
		flagWords int
	)

	rootCmd := &cobra.Command{
		Use:   "typing-test",
		Short: "TIKITIKI — Terminal Typing Speed Test with prose & code snippet modes",
		Long:  "TIKITIKI is a fast, distraction-free terminal typing speed test supporting English, Indonesian, Go, Python, and JavaScript.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()

			langChanged := cmd.Flags().Changed("lang")
			timeChanged := cmd.Flags().Changed("time")
			wordsChanged := cmd.Flags().Changed("words")

			if timeChanged && wordsChanged {
				return fmt.Errorf("--time and --words cannot be used together")
			}
			if timeChanged && flagTime <= 0 {
				return fmt.Errorf("--time must be greater than 0")
			}
			if wordsChanged && flagWords <= 0 {
				return fmt.Errorf("--words must be greater than 0")
			}

			var directTest *ui.TestConfig
			if langChanged || timeChanged || wordsChanged {
				lang := cfg.DefaultLang
				if langChanged {
					norm, err := content.NormalizeLanguage(flagLang)
					if err != nil {
						return err
					}
					lang = norm
				}

				tc := ui.TestConfig{
					Language:   lang,
					Mode:       cfg.DefaultMode,
					TimeSec:    cfg.DefaultTime,
					WordCount:  cfg.DefaultWords,
					AutoIndent: cfg.AutoIndent,
				}
				if timeChanged {
					tc.Mode = "time"
					tc.TimeSec = flagTime
				} else if wordsChanged {
					tc.Mode = "words"
					tc.WordCount = flagWords
				}
				effective := tc.EffectiveConfig()
				directTest = &effective
			}

			model := app.NewModel(cfg, directTest)
			p := tea.NewProgram(model, tea.WithAltScreen())
			_, err := p.Run()
			return err
		},
	}

	rootCmd.Flags().StringVarP(&flagLang, "lang", "l", "", "language (en, id, go, python, js)")
	rootCmd.Flags().IntVarP(&flagTime, "time", "t", 0, "time limit in seconds (e.g. 15, 30, 60)")
	rootCmd.Flags().IntVarP(&flagWords, "words", "w", 0, "word count (e.g. 10, 25, 50)")

	rootCmd.AddCommand(newHistoryCmd())
	return rootCmd
}

func newHistoryCmd() *cobra.Command {
	var limit int

	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show saved typing test history and personal best",
		RunE: func(cmd *cobra.Command, args []string) error {
			records := storage.Load()
			if len(records) == 0 {
				fmt.Println("Belum ada riwayat tes.")
				return nil
			}

			summary := storage.Summarize(records, limit)
			if summary.OverallBest != nil {
				fmt.Printf("Personal Best : %.1f WPM (%s, %s)\n",
					summary.OverallBest.WPM,
					content.LanguageName(summary.OverallBest.Language),
					summary.OverallBest.Mode)
			}
			fmt.Printf("Rata-rata     : %.1f WPM\n", summary.AverageWPM)
			fmt.Printf("Total Tes     : %d\n\n", summary.TotalTests)

			tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "TANGGAL\tBAHASA\tMODE\tWPM\tRAW\tAKURASI\tERROR")
			for _, r := range summary.Recent {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%.1f\t%.1f\t%.1f%%\t%d\n",
					r.Timestamp.Local().Format("2006-01-02 15:04"),
					content.LanguageName(r.Language),
					r.Mode,
					r.WPM,
					r.RawWPM,
					r.Accuracy,
					r.Errors,
				)
			}
			return tw.Flush()
		},
	}

	cmd.Flags().IntVarP(&limit, "limit", "n", 15, "maximum number of recent entries to display")
	return cmd
}
