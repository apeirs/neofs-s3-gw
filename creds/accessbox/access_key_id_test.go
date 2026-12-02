package accessbox

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mr-tron/base58"
	oidtest "github.com/nspcc-dev/neofs-sdk-go/object/id/test"
	"github.com/stretchr/testify/require"
)

func TestParseAccessKeyID(t *testing.T) {
	contractID := []byte{0, 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	contractAccessKeyID := base58.Encode(contractID)
	legacyAddress := oidtest.Address()
	legacyAccessKeyID := strings.ReplaceAll(legacyAddress.String(), "/", "0")

	for _, tc := range []struct {
		name   string
		value  string
		source AccessKeyIDSource
	}{
		{
			name:   "contract",
			value:  contractAccessKeyID,
			source: AccessKeyIDSourceContract,
		},
		{
			name:   "legacy",
			value:  legacyAccessKeyID,
			source: AccessKeyIDSourceLegacy,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := ParseAccessKeyID(tc.value)
			require.NoError(t, err)
			require.Equal(t, tc.source, id.Source())

			switch tc.source {
			case AccessKeyIDSourceContract:
				got, ok := id.ContractID()
				require.True(t, ok)
				require.Equal(t, contractID, got)

				got[0]++
				got, ok = id.ContractID()
				require.True(t, ok)
				require.Equal(t, contractID, got)

				_, ok = id.LegacyAddress()
				require.False(t, ok)
			case AccessKeyIDSourceLegacy:
				got, ok := id.LegacyAddress()
				require.True(t, ok)
				require.Equal(t, legacyAddress, got)

				_, ok = id.ContractID()
				require.False(t, ok)
			}
		})
	}
}

func TestParseAccessKeyIDContractDecodedLength(t *testing.T) {
	for _, tc := range []struct {
		name       string
		contractID []byte
	}{
		{
			name:       "leading zero bytes",
			contractID: make([]byte, contractAccessBoxIDSize),
		},
		{
			name:       "largest value",
			contractID: bytes.Repeat([]byte{0xff}, contractAccessBoxIDSize),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := base58.Encode(tc.contractID)

			id, err := ParseAccessKeyID(value)
			require.NoError(t, err)
			require.Equal(t, AccessKeyIDSourceContract, id.Source())
			got, ok := id.ContractID()
			require.True(t, ok)
			require.Equal(t, tc.contractID, got)
		})
	}
}

func TestNewLegacyAccessKeyID(t *testing.T) {
	address := oidtest.Address()
	id := NewLegacyAccessKeyID(address)

	require.Equal(t, AccessKeyIDSourceLegacy, id.Source())
	got, ok := id.LegacyAddress()
	require.True(t, ok)
	require.Equal(t, address, got)
	_, ok = id.ContractID()
	require.False(t, ok)
}

func TestParseAccessKeyIDInvalid(t *testing.T) {
	legacyAccessKeyID := strings.ReplaceAll(oidtest.Address().String(), "/", "0")
	shortContractID := base58.Encode(make([]byte, contractAccessBoxIDSize-1))
	longContractID := base58.Encode(bytes.Repeat([]byte{0xff}, contractAccessBoxIDSize+1))
	invalidLegacyAccessKeyID := strings.Repeat("a", 24) + "0" + strings.Repeat("b", 24)

	for _, tc := range []struct {
		name        string
		value       string
		errContains string
	}{
		{name: "empty", value: ""},
		{name: "invalid Base58", value: "O"},
		{
			name:        "short raw Base58 contract ID",
			value:       shortContractID,
			errContains: "ID length",
		},
		{
			name:        "long raw Base58 contract ID does not route to legacy",
			value:       longContractID,
			errContains: "contract ID length",
		},
		{name: "multiple legacy separators", value: legacyAccessKeyID + "0"},
		{name: "invalid legacy address", value: invalidLegacyAccessKeyID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := ParseAccessKeyID(tc.value)
			require.ErrorIs(t, err, ErrInvalidAccessKeyID)
			require.Empty(t, id.Source())
			if tc.errContains != "" {
				require.ErrorContains(t, err, tc.errContains)
			}
		})
	}
}
