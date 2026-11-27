package health

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsAlertThresholdReached(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name               string
		destinationHealths []Health
		isReached          bool
	}{
		{name: "is not reached without destinations", destinationHealths: nil, isReached: false},
		{
			name:               "is reached when the only destination is overdue",
			destinationHealths: []Health{HealthOverdue},
			isReached:          true,
		},
		{
			name:               "is not reached when one of two destinations is overdue",
			destinationHealths: []Health{HealthHealthy, HealthOverdue},
			isReached:          false,
		},
		{
			name:               "is reached when two of three destinations are overdue",
			destinationHealths: []Health{HealthHealthy, HealthOverdue, HealthOverdue},
			isReached:          true,
		},
		{
			name:               "is not reached when one of three destinations is overdue",
			destinationHealths: []Health{HealthHealthy, HealthHealthy, HealthOverdue},
			isReached:          false,
		},
		{
			name: "is reached when four of six destinations are overdue",
			destinationHealths: []Health{
				HealthHealthy, HealthHealthy, HealthOverdue, HealthOverdue, HealthOverdue, HealthOverdue,
			},
			isReached: true,
		},
		{
			name: "is not reached when three of six destinations are overdue",
			destinationHealths: []Health{
				HealthHealthy, HealthHealthy, HealthHealthy, HealthOverdue, HealthOverdue, HealthOverdue,
			},
			isReached: false,
		},
		{
			name: "is not reached when failed attempts and new storages wait for their deadline",
			destinationHealths: []Health{
				HealthHealthy, HealthFailed, HealthFailed, HealthInitializing, HealthInitializing,
			},
			isReached: false,
		},
		{
			name: "is reached when three of nine destinations are healthy and new ones are overdue",
			destinationHealths: []Health{
				HealthHealthy, HealthHealthy, HealthHealthy,
				HealthOverdue, HealthOverdue, HealthOverdue, HealthOverdue, HealthOverdue, HealthOverdue,
			},
			isReached: true,
		},
		{
			name:               "is not reached when every destination waits",
			destinationHealths: []Health{HealthFailed, HealthInitializing},
			isReached:          false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			destinations := make([]DestinationHealth, 0, len(testCase.destinationHealths))
			for _, destinationHealth := range testCase.destinationHealths {
				destinations = append(destinations, DestinationHealth{Health: destinationHealth})
			}

			assert.Equal(t, testCase.isReached, isAlertThresholdReached(destinations))
		})
	}
}
