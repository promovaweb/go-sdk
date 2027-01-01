package supabasetest_test

import (
	"context"
	"fmt"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	"github.com/promovaweb/go-sdk/connectors/supabase/supabasetest"
)

// ExampleNewServer demonstrates testing ManagementClient against an in-memory
// supabasetest.Server.
func ExampleNewServer() {
	srv := supabasetest.NewServer()
	defer srv.Close()

	srv.SeedProject(supabase.ProjectWithDatabaseResponse{ID: "abcdefghijklmnopqrst", Name: "Billing"})

	mgmt, err := srv.ManagementClient()
	if err != nil {
		panic(err)
	}

	projects, _, err := mgmt.Projects.ListProjects(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(len(projects), projects[0].Name)
	// Output: 1 Billing
}
