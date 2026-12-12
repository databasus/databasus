package local

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages/internal/providers"
)

const probeContent = "databasus storage test"

func Probe(ctx context.Context, folders providers.LocalFolders) error {
	provider := New(Deps{Folders: folders, Repositories: Repositories{}, WrapDestination: nil})
	return provider.probeStorage(ctx)
}

func (p *Provider) probeStorage(ctx context.Context) error {
	for _, path := range []string{p.folders.TempFolder, p.folders.DataFolder} {
		if err := p.probeFolder(
			ctx,
			storageFolder{folders: providers.LocalFolders{DataFolder: path}},
		); err != nil {
			return err
		}
	}
	return nil
}

func (p *Provider) probeFolder(ctx context.Context, folder storageFolder) error {
	err := p.write(ctx, folder, writeRequest{
		name:    ".databasus-storage-test-" + uuid.NewString(),
		source:  providers.NewFile{Content: strings.NewReader(probeContent)},
		isProbe: true,
	})
	if err != nil {
		return fmt.Errorf("%w: storage folder %s: %w", ErrProbeSaveFailed, folder.getPath(), err)
	}
	return nil
}
