package providers

type FileDestination struct {
	Endpoint             string
	Region               string
	Bucket               string
	Prefix               string
	IsVirtualHostedStyle bool
}
