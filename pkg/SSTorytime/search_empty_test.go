//**************************************************************
//
// Tests for empty quotes:  go test -vet=off ./pkg/SSTorytime
//
//**************************************************************

package SSTorytime_test

import (
	"testing"

	SST "github.com/markburgess/SSTorytime/pkg/SSTorytime"
)

//**************************************************************

func TestEmptyQuotes(t *testing.T) {

	for _,query := range []string{`""`,`"`,`door ""`} {
		SST.MinMaxPolicy(SST.DecodeSearchField(query)) // this was where it ended
	}

	if SST.IsNPtrStr("") || !SST.IsNPtrStr("(1,2)") {
		t.Error("IsNPtrStr should accept (1,2) and nothing empty")
	}
}
