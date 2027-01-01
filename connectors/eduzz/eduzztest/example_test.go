package eduzztest_test

import (
	"context"
	"fmt"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	"github.com/promovaweb/go-sdk/connectors/eduzz/eduzztest"
)

// ExampleNewServer demonstrates testing application code against the in-memory
// fake Eduzz server without real credentials or network calls.
func ExampleNewServer() {
	var t testing.T
	srv := eduzztest.NewServer(&t, eduzztest.WithProducts(eduzz.Product{
		ID:   "prod_100",
		Name: "Go Course",
	}))
	defer srv.Close()

	client := srv.Client()
	prod, _, err := client.MyEduzz.GetProduct(context.Background(), "prod_100")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(prod.ID, prod.Name)
	// Output:
	// prod_100 Go Course
}
