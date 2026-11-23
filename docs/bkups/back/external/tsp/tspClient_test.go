package tsp

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateIdentity(t *testing.T) {

	invoiceDate := time.Date(2020, 07, 20, 0, 0, 0, 0, time.UTC)
	res, err := calculateMaliatIdentity(&invoiceDate, 12)

	assert.NoError(t, err)
	assert.Truef(t, res == "DEF5GH0481F000000000C2", fmt.Sprintf("got: %s, want: DEF5GH0481F000000000C2", res))

}
