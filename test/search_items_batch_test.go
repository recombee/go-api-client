// This file is auto-generated

package test

import (
	"context"
	"github.com/recombee/go-api-client/v6/recombee/bindings"
	"github.com/recombee/go-api-client/v6/recombee/requests"
	"testing"
	"time"
)

func TestSearchItemsInBatch(t *testing.T) {
	defaultTestSetUp(t)
	recommsTestSetUp(t)
	// it 'finds "hello"'
	// it 'does not find random string'
	// it 'returnProperties'
	// it 'with facets'
	// it 'fails with empty facets list'
	client := createClient(t)
	var resp2 interface{}
	var err error
	useVars(resp2, err)

	resp2, err = client.NewCreateFacet("str_property", "itemProperty", "Test Facet").Send()
	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(35 * time.Second)
	var reqs = []requests.Request{
		client.NewSearchItems("entity_id", "hell", 9),
		client.NewSearchItems("entity_id", "sdhskldf", 9),
		client.NewSearchItems("entity_id", "hell", 9).SetReturnProperties(true),
		client.NewSearchItems("entity_id", "hell", 9).SetFacets(bindings.FacetsRequest{List: &[]string{"str_property"}}),
		client.NewSearchItems("entity_id", "hell", 9).SetFacets(bindings.FacetsRequest{List: &[]string{}}),
	}

	batchResponse, err := client.NewBatch(reqs).SendWithContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, 200, batchResponse[0].StatusCode)
	assertEqual(t, 1, len((*(batchResponse[0].Result.(*bindings.SearchResponse))).Recomms))
	assertEqual(t, 200, batchResponse[1].StatusCode)
	assertEqual(t, 0, len((*(batchResponse[1].Result.(*bindings.SearchResponse))).Recomms))
	assertEqual(t, 200, batchResponse[2].StatusCode)
	assertEqual(t, 1, len((*(batchResponse[2].Result.(*bindings.SearchResponse))).Recomms))
	assertEqual(t, 200, batchResponse[3].StatusCode)
	assertEqual(t, 1, len((*(batchResponse[3].Result.(*bindings.SearchResponse))).Facets.Values))
	assertEqual(t, 400, batchResponse[4].StatusCode)
}
