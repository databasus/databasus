package s3

import (
	"context"
	"io"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/crypto"
	io_utils "databasus-backend/internal/lib/iox"
	"databasus-backend/internal/modules/storages/internal/providers"
)

type Deps struct {
	MaxPartsPerObject int
	Clock             clock.Source
	Repositories      Repositories
	FieldEncryptor    *crypto.FieldEncryptor
}

type Provider struct {
	clock          clock.Source
	repository     *settingsRepository
	fieldEncryptor *crypto.FieldEncryptor
	transports     sharedTransports
	bucketRegions  *bucketRegionCache
	partLayout     partLayout
	// The zero value takes the production budget; tests shrink the delays.
	uploadRetry io_utils.TransferRetryPolicySpec
}

// partLayout is how a file is split into objects. Tests shrink it, because rolling at the production
// 4800 MiB object boundary would need about 5 GiB per case.
type partLayout struct {
	maxPreparedSize   int64
	innerPartSize     int
	maxPartsPerObject int
}

func New(deps Deps) *Provider {
	maxParts := deps.MaxPartsPerObject
	if maxParts == 0 {
		maxParts = defaultMaxPartsPerObject
	}
	return &Provider{
		clock:          deps.Clock,
		repository:     deps.Repositories.settings,
		fieldEncryptor: deps.FieldEncryptor,
		transports:     newSharedTransports(),
		bucketRegions:  newBucketRegionCache(),
		partLayout:     partLayout{innerPartSize: defaultInnerPartSize, maxPartsPerObject: maxParts},
		uploadRetry:    io_utils.TransferRetryPolicySpec{MaxAttemptsWithoutProgress: 0, BaseDelay: 0},
	}
}

func (p *Provider) RequiresRegisteredCleanup() bool {
	return true
}

func (p *Provider) GetType() providers.Type {
	return providers.TypeS3
}

func (p *Provider) GetRepository() providers.SettingsRepository {
	return p.repository
}

func (p *Provider) Validate(settings providers.Settings) error {
	s3Settings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return err
	}

	if s3Settings.ObjectLockDays != nil {
		if _, err := getDeadline(p.clock.Now(), *s3Settings.ObjectLockDays); err != nil {
			return providers.NewInvalidSettingError(
				"objectLockDays",
				"must be positive and produce a valid retention date",
			)
		}
	}

	if s3Settings.Bucket == "" {
		return providers.NewInvalidSettingError("s3Bucket", "is required")
	}

	var fields []apierror.FieldError

	if _, problem := s3Settings.getValidatedEndpoint(); problem != nil {
		fields = append(fields, *problem)
	}

	if s3Settings.AccessKey == "" {
		fields = append(fields, apierror.FieldError{Field: "settings.s3AccessKey", Detail: "is required"})
	}

	if s3Settings.SecretKey == "" {
		fields = append(fields, apierror.FieldError{Field: "settings.s3SecretKey", Detail: "is required"})
	}

	if len(fields) > 0 {
		return apierror.NewInvalidFieldsProblem(fields)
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

	if incomingSettings.Prefix != storedSettings.Prefix {
		return nil, providers.NewFixedSettingError("s3Prefix")
	}

	isAddressChanged := incomingSettings.Endpoint != storedSettings.Endpoint

	if incomingSettings.AccessKey == "" && !isAddressChanged {
		incomingSettings.AccessKey = storedSettings.AccessKey
	}

	if incomingSettings.SecretKey == "" && !isAddressChanged {
		incomingSettings.SecretKey = storedSettings.SecretKey
	}

	return incomingSettings, nil
}

func (p *Provider) SaveFile(ctx context.Context, file providers.FileAccess, content io.Reader) error {
	targetBucket, err := p.newBucket(file.Settings)
	if err != nil {
		return err
	}

	targetBucket.recordDeadline = file.RecordDeadline
	return targetBucket.saveFile(ctx, file, content)
}

func (p *Provider) OpenFile(ctx context.Context, file providers.FileAccess) (io.ReadCloser, error) {
	targetBucket, err := p.newBucket(file.Settings)
	if err != nil {
		return nil, err
	}

	return targetBucket.openFile(ctx, file.Logger, file.FileName)
}

func (p *Provider) DeleteFile(ctx context.Context, file providers.FileAccess) error {
	targetBucket, err := p.newBucket(file.Settings)
	if err != nil {
		return err
	}

	return targetBucket.deleteFile(ctx, file)
}

func (p *Provider) TestConnection(ctx context.Context, location providers.Location) error {
	targetBucket, err := p.newBucket(location.Settings)
	if err != nil {
		return err
	}

	return targetBucket.testConnection(ctx)
}

func (p *Provider) newBucket(settings providers.Settings) (*bucket, error) {
	s3Settings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	return &bucket{provider: p, settings: s3Settings}, nil
}
