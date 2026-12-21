package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/Obedience-Corp/obey-go-sdk/pkg/obey"
)

// Needs Obey 0.15.0 or later. The pool name is both provider and model.
func main() {
	pool := "team-pool"
	if len(os.Args) > 1 {
		pool = os.Args[1]
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	client, err := obey.NewClientFromPath()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	status, err := client.Pools(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range status.Pools {
		for _, m := range p.Members {
			fmt.Printf("%s/%s health=%s free slots=%d context=%d\n", p.Name, m.ID, m.Health, m.AvailableSlots, m.Context)
		}
	}

	result, err := client.RunPrompt(ctx, "Summarize the current project", &obey.RunOptions{
		SessionOptions: obey.SessionOptions{Provider: pool, Model: pool, MinContext: 16384},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Text)

	usage, err := client.UsageRollup(ctx, obey.UsageRollupRequest{Since: "24h", By: []string{"machine"}})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range usage.Rows {
		fmt.Printf("machine=%s attempts=%d in=%d out=%d\n", row.Machine, row.Attempts, row.TokensInput, row.TokensOutput)
	}
}
