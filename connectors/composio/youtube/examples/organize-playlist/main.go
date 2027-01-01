// Command organize-playlist adds a video to an existing YouTube playlist using
// [youtube.Client.AddVideoToPlaylist].
//
// Requires COMPOSIO_CONFIRM_WRITE=yes because it modifies the playlist.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// main runs the organize-playlist example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to add a video to a playlist")
	}

	playlistID := strings.TrimSpace(os.Getenv("YOUTUBE_PLAYLIST_ID"))
	videoID := strings.TrimSpace(os.Getenv("YOUTUBE_VIDEO_ID"))
	if playlistID == "" || videoID == "" {
		log.Fatal("set YOUTUBE_PLAYLIST_ID and YOUTUBE_VIDEO_ID")
	}

	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create YouTube client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, _, err := client.AddVideoToPlaylist(ctx, youtube.AddVideoToPlaylistParams{
		PlaylistID: playlistID,
		VideoID:    videoID,
	})
	if err != nil {
		log.Fatalf("add video to playlist: %v", err)
	}

	fmt.Printf("video %s added to playlist %s (%s)\n", videoID, playlistID, res.String())
}
