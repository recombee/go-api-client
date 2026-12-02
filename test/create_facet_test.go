// This file is auto-generated

package test

import (
	"testing"
)

func TestCreateFacet(t *testing.T) {
	var resp string
	var resp2 interface{}
	var err error
	useVars(resp, resp2, err)

	defaultTestSetUp(t)
	client := createClient(t)

	// it 'creates facet'
	resp, err = client.NewCreateFacet("str_property", "itemProperty", "Test Facet").SetEnabled(true).Send()
	if err != nil {
		t.Fatal(err)
	}
	resp, err = client.NewCreateFacet("str_property", "itemProperty", "Test Facet").Send()
	checkErrorResponse(t, err, 409)
}
