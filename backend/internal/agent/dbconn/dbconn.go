package dbconn

type Conn struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}
