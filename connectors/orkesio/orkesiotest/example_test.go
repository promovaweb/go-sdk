package orkesiotest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// ExampleNewServer demonstrates running the strict fake Orkesio server in tests.
func ExampleNewServer() {
	srv := orkesiotest.NewServer(&testing.T{})
	defer srv.Close()

	client, err := srv.Client()
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	msg, _, err := client.Messages.Send(context.Background(), orkesio.SendMessageParams{
		To:   "5511999990001",
		Type: "text",
		Text: "Hello from Orkesio!",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(msg.Status)
	// Output: queued
}
