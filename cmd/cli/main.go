package main

import (
	"fmt"
	"log"
	"os"

	"github.com/katistix/logscale/internal/engine"
	"github.com/spf13/cobra"
)

func main() {
	var ignoreCase bool
	var exactMatch bool
	var coreCount int

	var rootCmd = &cobra.Command{
		Use:   "logscale [pattern] [file]",
		Short: "A high-performance log filter",
		Args:  cobra.MinimumNArgs(1), // Allows pattern, or pattern + file
		Run: func(cmd *cobra.Command, args []string) {
			pattern := args[0]

			fmt.Printf("Using %d concurrent processes.\n", coreCount)

			if len(args) > 1 {

				if exactMatch {
					fmt.Printf("Searching for exact matches of: %s\n\n", pattern)

					var matchesSent int64 = 0
					matchStream, err := engine.SearchFile(args[1], []byte(pattern), coreCount)
					if err != nil {
						log.Fatalf("Engine failed to start: %v", err)
					}

					for match := range matchStream {
						// Print the match to stdout (or we could send it somewhere else)
						fmt.Print(string(match.Line))

						matchesSent++
					}

					fmt.Printf("\nSearch complete! Found %d matches.", matchesSent)

				} else {
					fmt.Println("Regex match not implemented yet, please use -x for exact matching.")
				}

			} else {
				// If no file is provided, we can read from stdin
				fmt.Println("Reading from stdin is not implemented yet. Pattern:", pattern)
			}
		},
	}

	// Flags
	rootCmd.Flags().IntVarP(&coreCount, "cores", "c", 1, "Use specified number of CPU cores for searching")
	rootCmd.Flags().BoolVarP(&ignoreCase, "ignore-case", "i", false, "Ignore case distinctions")
	rootCmd.Flags().BoolVarP(&exactMatch, "exact", "x", false, "Exact matching (no regex)")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	fmt.Println("")
}
