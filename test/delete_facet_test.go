// This file is auto-generated

package test

import (
	"testing"
	"time"
)

func TestDeleteFacet(t *testing.T) {
	var resp string
	var resp2 interface{}
	var err error
	useVars(resp, resp2, err)

	defaultTestSetUp(t)
	client := createClient(t)

	// it 'deletes facet'
	time.Sleep(10 * time.Second)
	resp2, err = client.NewCreateFacet("str_property", "itemProperty", "Test Facet").Send()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Second)
	resp, err = client.NewDeleteFacet("str_property").Send()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Second)
	resp, err = client.NewDeleteFacet("str_property").Send()
	checkErrorResponse(t, err, 404)
}
