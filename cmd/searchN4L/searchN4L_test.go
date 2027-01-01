//**************************************************************
//
// Tests for the command line:  go test -vet=off ./cmd/searchN4L
//
//**************************************************************

package main

import (
	"reflect"
	"testing"

	SST "github.com/markburgess/SSTorytime/pkg/SSTorytime"
)

//**************************************************************

func TestQuotesInArguments(t *testing.T) {

	for _,test := range []struct{ args,name,from,to []string } {

		{args: []string{"range rover"},     name: []string{"range rover"}},
		{args: []string{`"range rover"`},   name: []string{"range rover"}},
		{args: []string{"range","rover"},   name: []string{"range","rover"}},

		// The whole search as one argument, or one for each word

		{args: []string{`\from "!start!" \to "!target 1!"`},
			from: []string{"!start!"}, to: []string{"!target 1!"}},
		{args: []string{`\from`,"!start!",`\to`,"!target 1!"},
			from: []string{"!start!"}, to: []string{"!target 1!"}},
	} {
		search := SST.DecodeSearchField(JoinArgs(test.args))

		if !reflect.DeepEqual(search.Name,test.name) ||
			!reflect.DeepEqual(search.From,test.from) ||
			!reflect.DeepEqual(search.To,test.to) {

			t.Errorf("%q gave name %q from %q to %q",test.args,search.Name,search.From,search.To)
		}
	}
}
