package orkesio_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
)

// ExampleClient_Messages demonstrates sending a text message against orkesiotest.
func ExampleClient_Messages() {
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
		Text: "Hello from orkesio-sdk-go!",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(msg.ID, msg.Status)
	// Output: msg_queued_1 queued
}
