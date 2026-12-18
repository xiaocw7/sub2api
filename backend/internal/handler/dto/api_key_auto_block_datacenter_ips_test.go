package dto

import (
	"testing"

	"xiaociwei/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyDTOAutoBlockDatacenterIPsRoundTrip(t *testing.T) {
	require.False(t, APIKeyFromService(&service.APIKey{}).AutoBlockDatacenterIPs)
	require.True(t, APIKeyFromService(&service.APIKey{
		AutoBlockDatacenterIPs: true,
	}).AutoBlockDatacenterIPs)
}
