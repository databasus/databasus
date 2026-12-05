package httpapi

import (
	"context"
	"math"

	filesengine "databasus-backend/internal/engines/files"
	"databasus-backend/internal/modules/databases/internal/filescan"
	"databasus-backend/internal/modules/users"
)

func (h *Handler) StartFileScan(
	ctx context.Context,
	request StartFileScanRequestObject,
) (StartFileScanResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	target, err := toSettingsTarget(*request.Body)
	if err != nil {
		return nil, err
	}

	startedScan, err := h.fileScans.StartScan(ctx, actor, target)
	if err != nil {
		return nil, err
	}

	return StartFileScan202JSONResponse(toFileScanBody(startedScan)), nil
}

func (h *Handler) GetFileScan(
	ctx context.Context,
	request GetFileScanRequestObject,
) (GetFileScanResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	foundScan, err := h.fileScans.GetScan(ctx, actor, request.FileScanId)
	if err != nil {
		return nil, err
	}

	return GetFileScan200JSONResponse(toFileScanBody(foundScan)), nil
}

func (h *Handler) CancelFileScan(
	ctx context.Context,
	request CancelFileScanRequestObject,
) (CancelFileScanResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	cancelledScan, err := h.fileScans.CancelScan(ctx, actor, request.FileScanId)
	if err != nil {
		return nil, err
	}

	return CancelFileScan200JSONResponse(toFileScanBody(cancelledScan)), nil
}

func toFileScanBody(snapshot filescan.Snapshot) FileScan {
	progress := snapshot.Progress
	excludedByPattern := make([]FileScanPatternSums, 0, len(snapshot.ExclusionPatterns))

	for index, pattern := range snapshot.ExclusionPatterns {
		var excludedSums filesengine.EntrySums
		if index < len(progress.ExcludedByPattern) {
			excludedSums = progress.ExcludedByPattern[index]
		}

		excludedByPattern = append(excludedByPattern, FileScanPatternSums{
			Pattern:  pattern,
			Excluded: toFileScanSums(excludedSums),
		})
	}

	return FileScan{
		Id:                 snapshot.ID,
		Status:             FileScanStatus(snapshot.Status),
		Included:           toFileScanSums(progress.Included),
		Total:              toFileScanSums(progress.Total),
		ExcludedByPattern:  excludedByPattern,
		UnreadableCount:    progress.UnreadableCount,
		UnreadablePaths:    toNonNilStrings(progress.FirstUnreadablePaths),
		SkippedSocketCount: progress.SkippedSockets,
		SkippedFifoCount:   progress.SkippedFifos,
		SkippedDeviceCount: progress.SkippedDevices,
		CurrentDirectory:   toOptionalValue(progress.CurrentDirectory),
		ElapsedSeconds:     int64(math.Floor(snapshot.Elapsed.Seconds())),
		FailureReason:      toOptionalValue(snapshot.FailureReason),
	}
}

func toFileScanSums(sums filesengine.EntrySums) FileScanSums {
	return FileScanSums{FileCount: sums.Files, DirectoryCount: sums.Directories, SizeBytes: sums.Bytes}
}
