package health

// isAlertThresholdReached tells whether at most a third of the counted destinations hold a fresh
// copy. Only healthy and overdue destinations count: a destination whose latest attempt failed may
// still be fixed by a retry or the next run before its deadline, and one waiting for its first copy
// owes nothing yet. So a short network failure or a few failing storages among healthy ones alert
// nobody, while the section still shows them.
func isAlertThresholdReached(destinations []DestinationHealth) bool {
	healthyCount, countedCount := 0, 0

	for _, destination := range destinations {
		switch destination.Health {
		case HealthHealthy:
			healthyCount++
			countedCount++
		case HealthOverdue:
			countedCount++
		case HealthFailed, HealthNotConfigured, HealthInitializing, HealthPartial, HealthStopped, HealthResuming:
		}
	}

	return countedCount > 0 && healthyCount*3 <= countedCount
}
