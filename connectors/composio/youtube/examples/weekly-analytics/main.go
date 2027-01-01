// Command weekly-analytics queries YouTube Analytics for the last 7 days and
// prints the top 5 videos by views using [youtube.Client.QueryAnalytics].
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// main runs the weekly-analytics example.
func main() {
	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create YouTube client: %v", err)
	}

	end := time.Now().UTC()
	start := end.AddDate(0, 0, -7)
	maxResults := int64(5)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, _, err := client.QueryAnalytics(ctx, youtube.QueryAnalyticsParams{
		IDs:        "channel==MINE",
		StartDate:  start.Format("2006-01-02"),
		EndDate:    end.Format("2006-01-02"),
		Metrics:    "views,estimatedMinutesWatched,likes",
		Dimensions: "video",
		Sort:       "-views",
		MaxResults: &maxResults,
	})
	if err != nil {
		log.Fatalf("query YouTube Analytics: %v", err)
	}

	var report struct {
		Rows [][]any `json:"rows"`
	}
	if err := res.Decode(&report); err != nil {
		log.Fatalf("decode analytics response: %v", err)
	}

	fmt.Printf("top %d videos (%s to %s):\n", len(report.Rows), start.Format("2006-01-02"), end.Format("2006-01-02"))
	for i, row := range report.Rows {
		fmt.Printf("%d. %v\n", i+1, row)
	}
}
