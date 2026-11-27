package configs

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/users"
)

// DestinationChoice is a storage root admin can select or exclude, without its settings.
type DestinationChoice struct {
	StorageID     uuid.UUID
	StorageName   string
	StorageType   storages.Type
	WorkspaceID   uuid.UUID
	WorkspaceName string
	IsSelected    bool
	IsExcluded    bool
}

type DestinationChoiceQuery struct {
	Limit int
	After *string
	Query *string
}

type DestinationChoicePage struct {
	Items      []DestinationChoice
	NextCursor *string
}

// choiceCursor is the position after the last choice of a page. Choices are ordered by workspace
// name, storage name and storage ID across modules, so the page is assembled in Go.
type choiceCursor struct {
	WorkspaceName string    `json:"w"`
	StorageName   string    `json:"s"`
	StorageID     uuid.UUID `json:"i"`
}

// ListDestinationChoices pages every storage of every workspace. An instance holds few enough
// storages that reading them all is cheaper than a cross-module join.
func (s *Service) ListDestinationChoices(
	ctx context.Context,
	actor users.Actor,
	query DestinationChoiceQuery,
) (DestinationChoicePage, error) {
	if _, err := s.users.RequireRootAdmin(ctx, actor); err != nil {
		return DestinationChoicePage{}, err
	}

	var after *choiceCursor
	if query.After != nil {
		decoded, err := decodeChoiceCursor(*query.After)
		if err != nil {
			return DestinationChoicePage{}, newInvalidCursorProblem()
		}

		after = &decoded
	}

	choices, err := s.loadChoices(ctx)
	if err != nil {
		return DestinationChoicePage{}, err
	}

	choices = filterChoices(choices, query.Query)
	slices.SortFunc(choices, compareChoices)

	return pageChoices(choices, after, query.Limit), nil
}

func (s *Service) loadChoices(ctx context.Context) ([]DestinationChoice, error) {
	allStorages, err := s.storages.GetAllStorages(ctx)
	if err != nil {
		return nil, err
	}

	workspaceIDs := make([]uuid.UUID, 0, len(allStorages))
	for _, storage := range allStorages {
		workspaceIDs = append(workspaceIDs, storage.WorkspaceID)
	}

	foundWorkspaces, err := s.workspaces.GetWorkspaces(ctx, uniqueIDs(workspaceIDs))
	if err != nil {
		return nil, err
	}

	workspaceNames := make(map[uuid.UUID]string, len(foundWorkspaces))
	for _, workspace := range foundWorkspaces {
		workspaceNames[workspace.ID] = workspace.Name
	}

	selectedStorageIDs, err := s.selectedStorages.list(ctx)
	if err != nil {
		return nil, err
	}

	excludedStorageIDs, err := s.excludedStorages.list(ctx)
	if err != nil {
		return nil, err
	}

	choices := make([]DestinationChoice, 0, len(allStorages))
	for _, storage := range allStorages {
		choices = append(choices, DestinationChoice{
			StorageID:     storage.ID,
			StorageName:   storage.Name,
			StorageType:   storage.Type,
			WorkspaceID:   storage.WorkspaceID,
			WorkspaceName: workspaceNames[storage.WorkspaceID],
			IsSelected:    slices.Contains(selectedStorageIDs, storage.ID),
			IsExcluded:    slices.Contains(excludedStorageIDs, storage.ID),
		})
	}

	return choices, nil
}

// GetDestinationSummaries describes the storages that are destinations now with the current storage
// and workspace names, in storage ID order.
func (s *Service) GetDestinationSummaries(ctx context.Context) ([]DestinationChoice, error) {
	destinationIDs, err := s.GetDestinationIDs(ctx)
	if err != nil {
		return nil, err
	}

	choices, err := s.loadChoices(ctx)
	if err != nil {
		return nil, err
	}

	destinationChoices := []DestinationChoice{}
	for _, choice := range choices {
		if slices.Contains(destinationIDs, choice.StorageID) {
			destinationChoices = append(destinationChoices, choice)
		}
	}

	slices.SortFunc(destinationChoices, func(left, right DestinationChoice) int {
		return compareIDs(left.StorageID, right.StorageID)
	})

	return destinationChoices, nil
}

func filterChoices(choices []DestinationChoice, query *string) []DestinationChoice {
	if query == nil || *query == "" {
		return choices
	}

	needle := strings.ToLower(*query)

	return slices.DeleteFunc(choices, func(choice DestinationChoice) bool {
		return !strings.Contains(strings.ToLower(choice.StorageName), needle) &&
			!strings.Contains(strings.ToLower(choice.WorkspaceName), needle)
	})
}

func compareChoices(left, right DestinationChoice) int {
	return cmp.Or(
		strings.Compare(left.WorkspaceName, right.WorkspaceName),
		strings.Compare(left.StorageName, right.StorageName),
		strings.Compare(left.StorageID.String(), right.StorageID.String()),
	)
}

func pageChoices(choices []DestinationChoice, after *choiceCursor, limit int) DestinationChoicePage {
	start := 0
	if after != nil {
		position := DestinationChoice{
			StorageID:     after.StorageID,
			StorageName:   after.StorageName,
			WorkspaceName: after.WorkspaceName,
			StorageType:   "",
			WorkspaceID:   uuid.Nil,
			IsSelected:    false,
			IsExcluded:    false,
		}
		start, _ = slices.BinarySearchFunc(choices, position, compareChoices)

		if start < len(choices) && compareChoices(choices[start], position) == 0 {
			start++
		}
	}

	end := min(start+limit, len(choices))
	page := DestinationChoicePage{Items: choices[start:end], NextCursor: nil}

	if end < len(choices) {
		last := choices[end-1]
		cursor := encodeChoiceCursor(choiceCursor{
			WorkspaceName: last.WorkspaceName,
			StorageName:   last.StorageName,
			StorageID:     last.StorageID,
		})
		page.NextCursor = &cursor
	}

	return page
}

func encodeChoiceCursor(cursor choiceCursor) string {
	encoded, _ := json.Marshal(cursor)

	return base64.RawURLEncoding.EncodeToString(encoded)
}

func decodeChoiceCursor(encoded string) (choiceCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return choiceCursor{}, err
	}

	var cursor choiceCursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return choiceCursor{}, err
	}

	return cursor, nil
}
