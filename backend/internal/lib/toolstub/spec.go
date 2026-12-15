package toolstub

type Spec struct {
	DesktopMarkers        string
	DesktopTemp           string
	IsReadingStdin        bool
	Script                string
	Output                string
	Diagnostic            string
	ExitCode              int
	IsDelayed             bool
	IsSchemaProbeIgnored  bool
	IsRejectingZstd       bool
	Padding               int
	RandomPrefix          int
	RandomSuffix          int
	CountFile             string
	CountRecord           string
	DefaultsCopy          string
	ArchiveCopy           string
	ContentsCopy          string
	Contents              string
	CredentialsRoot       string
	LeaderFile            string
	WorkerFile            string
	Gate                  string
	IsWaiting             bool
	Forward               string
	IsCheckingEnvironment bool
	IsDesktop             bool
}

type Invocation struct {
	Spec      Spec
	ArgsPath  string
	StdinPath string
}
