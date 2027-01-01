package asaastest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
)

// ExampleNewServer demonstrates testing Asaas customer operations against an
// in-memory fake server without network access.
func ExampleNewServer() {
	var t testing.T
	srv := asaastest.NewServer(&t, asaastest.WithCustomers(asaas.Customer{
		ID:      "cus_000000000001",
		Name:    "Maria Silva",
		CPFCNPJ: "12345678909",
	}))
	client, err := srv.Client()
	if err != nil {
		panic(err)
	}
	customer, _, err := client.Customers.Get(context.Background(), "cus_000000000001")
	if err != nil {
		panic(err)
	}
	fmt.Println(customer.Name)
	// Output: Maria Silva
}
