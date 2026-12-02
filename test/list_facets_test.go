// This file is auto-generated

package test

import (
	"github.com/recombee/go-api-client/v6/recombee/bindings"
	"testing"
	"time"
)

func TestListFacets(t *testing.T) {
	var resp bindings.ListFacetsResponse
	var resp2 interface{}
	var err error
	useVars(resp, resp2, err)

	defaultTestSetUp(t)
	client := createClient(t)

	// it 'lists existing facets'
	time.Sleep(10 * time.Second)
	resp2, err = client.NewCreateFacet("str_property", "itemProperty", "Test Facet").Send()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Second)
	resp, err = client.NewListFacets().Send()
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, 1, len(resp.Facets))
}
