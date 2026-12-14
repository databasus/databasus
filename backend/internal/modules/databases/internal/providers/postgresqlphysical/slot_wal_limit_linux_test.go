package postgresqlphysical

import (
	"testing"

	"github.com/stretchr/testify/assert"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
)

func TestToSlotWalLimitCheck(t *testing.T) {
	t.Parallel()

	const gigabyte = int64(1024 * 1024 * 1024)

	testCases := []struct {
		name                     string
		largestOtherSlotWalBytes int64
		isAboveProposedLimit     bool
	}{
		{name: "reports no lagging replica below the proposed limit", largestOtherSlotWalBytes: 9 * gigabyte},
		{name: "reports no lagging replica at the proposed limit", largestOtherSlotWalBytes: 10 * gigabyte},
		{
			name:                     "reports a lagging replica above the proposed limit",
			largestOtherSlotWalBytes: 10*gigabyte + 1,
			isAboveProposedLimit:     true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			slotWalLimitCheck := toSlotWalLimitCheck(pgphysical.SlotWalLimitCheck{
				LimitBytes:               nil,
				DatabasesSizeBytes:       gigabyte,
				CanSetLimit:              true,
				HasOtherSlots:            true,
				LargestOtherSlotWalBytes: testCase.largestOtherSlotWalBytes,
				IsManagedService:         false,
			})

			assert.Equal(t, 10*gigabyte, slotWalLimitCheck.ProposedLimitBytes)
			assert.Equal(t, testCase.isAboveProposedLimit, slotWalLimitCheck.IsOtherSlotAboveProposedLimit)
		})
	}
}
