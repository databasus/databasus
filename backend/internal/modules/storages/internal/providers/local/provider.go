package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"databasus-backend/internal/modules/storages/internal/providers"
)

const (
	localChunkSize = 8 * 1024 * 1024

	directoryPermissions = 0o755
)

type Deps struct {
	WrapDestination func(*os.File) Destination
	Repositories    Repositories
	Folders         providers.LocalFolders
}

type Provider struct {
	wrapDestination func(*os.File) Destination
	repository      *settingsRepository
	folders         providers.LocalFolders
}

func New(deps Deps) *Provider {
	return &Provider{
		wrapDestination: deps.WrapDestination,
		repository:      deps.Repositories.settings,
		folders:         deps.Folders,
	}
}

func (p *Provider) GetType() providers.Type {
	return providers.TypeLocal
}

func (p *Provider) GetRepository() providers.SettingsRepository {
	return p.repository
}

func (p *Provider) Validate(settings providers.Settings) error {
	localSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	if refusal, isRefused := getSubPathRefusal(localSettings.SubPath, p.folders); isRefused {
		return providers.NewInvalidSettingError("subPath", refusal)
	}

	return nil
}

func (p *Provider) MergeStoredSettings(merge providers.SettingsMerge) (providers.Settings, error) {
	incomingSettings, err := providers.CastSettings[Settings](merge.Incoming)
	if err != nil {
		return nil, err
	}

	storedSettings, err := providers.CastSettings[Settings](merge.Stored)
	if err != nil {
		return nil, err
	}

	if incomingSettings.SubPath != storedSettings.SubPath {
		return nil, providers.NewFixedSettingError("subPath")
	}

	return incomingSettings, nil
}

func (p *Provider) SaveFile(ctx context.Context, file providers.FileAccess, content io.Reader) error {
	return p.SaveNewFile(ctx, file, providers.NewFile{Content: content})
}

type Destination interface {
	io.WriteCloser
	Sync() error
}

func (p *Provider) SaveNewFile(ctx context.Context, file providers.FileAccess, source providers.NewFile) error {
	folder, err := newStorageFolder(p.folders, file.Settings)
	if err != nil {
		return err
	}
	return p.write(ctx, folder, writeRequest{name: file.FileName, source: source})
}

type writeRequest struct {
	name    string
	source  providers.NewFile
	isProbe bool
}

func (p *Provider) OpenFile(_ context.Context, file providers.FileAccess) (io.ReadCloser, error) {
	folder, err := newStorageFolder(p.folders, file.Settings)
	if err != nil {
		return nil, err
	}

	storageRoot, err := folder.openExisting()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", providers.ErrFileNotFound, file.FileName)
	}

	if err != nil {
		return nil, err
	}

	defer func() {
		_ = storageRoot.Close()
	}()

	openedFile, err := storageRoot.Open(file.FileName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", providers.ErrFileNotFound, file.FileName)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return openedFile, nil
}

func (p *Provider) DeleteFile(_ context.Context, file providers.FileAccess) error {
	folder, err := newStorageFolder(p.folders, file.Settings)
	if err != nil {
		return err
	}
	return removePublishedFile(folder, file.FileName)
}

func (p *Provider) TestConnection(ctx context.Context, location providers.Location) error {
	folder, err := newStorageFolder(p.folders, location.Settings)
	if err != nil {
		return err
	}
	return p.probeFolder(ctx, folder)
}

func (p *Provider) write(ctx context.Context, folder storageFolder, request writeRequest) (writeErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := folder.openOrCreate()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	if err = root.MkdirAll(filepath.Dir(request.name), directoryPermissions); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}
	file, err := root.OpenFile(request.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create destination: %w", err)
	}

	var target Destination = file
	shouldRemove := request.isProbe || request.source.Register != nil
	defer func() {
		if closeErr := target.Close(); closeErr != nil {
			writeErr = errors.Join(writeErr, fmt.Errorf("close destination: %w", closeErr))
		}
		if shouldRemove {
			if removeErr := removeFile(root, request.name); removeErr != nil {
				if request.isProbe {
					removeErr = fmt.Errorf("%w: %w", ErrProbeDeleteFailed, removeErr)
				}
				writeErr = errors.Join(writeErr, removeErr)
			}
		}
		if writeErr == nil {
			writeErr = ctx.Err()
		}
	}()

	if p.wrapDestination != nil {
		target = p.wrapDestination(file)
	}
	if request.source.Register != nil {
		if err = request.source.Register(); err != nil {
			return err
		}
		shouldRemove = false
	}

	if _, err = copyWithContext(ctx, target, request.source.Content); err != nil {
		return fmt.Errorf("write destination: %w", err)
	}
	if err = target.Sync(); err != nil {
		return fmt.Errorf("sync destination: %w", err)
	}
	return nil
}

// removePublishedFile counts a missing storage folder as a missing file and creates nothing.
func removePublishedFile(folder storageFolder, fileName string) error {
	storageRoot, err := folder.openExisting()
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	defer func() {
		_ = storageRoot.Close()
	}()

	return removeFile(storageRoot, fileName)
}

func removeFile(root *os.Root, fileName string) error {
	err := root.Remove(fileName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, localChunkSize)

	var written int64

	for {
		select {
		case <-ctx.Done():
			return written, ctx.Err()
		default:
		}

		nr, readErr := src.Read(buf)
		if nr > 0 {
			nw, writeErr := dst.Write(buf[:nr])

			written += int64(nw)
			if writeErr != nil {
				return written, writeErr
			}

			if nr != nw {
				return written, io.ErrShortWrite
			}
		}

		if readErr == io.EOF {
			return written, nil
		}

		if readErr != nil {
			return written, readErr
		}
	}
}
