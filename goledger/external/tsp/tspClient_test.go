package tsp

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateIdentity(t *testing.T) {

	invoiceDate := time.Date(2020, 07, 20, 0, 0, 0, 0, time.UTC)
	res, err := calculateMaliatIdentity(&invoiceDate, 12)

	assert.NoError(t, err)
	assert.Equal(t, "A1111E0481F000000000C7", res)

}
