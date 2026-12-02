// This file is auto-generated

package test

import (
	"context"
	"github.com/recombee/go-api-client/v6/recombee/requests"
	"testing"
)

func TestCreateFacetInBatch(t *testing.T) {
	defaultTestSetUp(t)
	// it 'creates facet'
	client := createClient(t)
	var resp2 interface{}
	var err error
	useVars(resp2, err)

	var reqs = []requests.Request{
		client.NewCreateFacet("str_property", "itemProperty", "Test Facet").SetEnabled(true),
		client.NewCreateFacet("str_property", "itemProperty", "Test Facet"),
	}

	batchResponse, err := client.NewBatch(reqs).SendWithContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, 201, batchResponse[0].StatusCode)
	assertEqual(t, 409, batchResponse[1].StatusCode)
}
