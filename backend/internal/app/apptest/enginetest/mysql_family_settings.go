package enginetest

import (
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func (s MysqlFamilyServer) NewMysqlSettings(version apiclient.MysqlVersion) apiclient.MysqlSettings {
	return apiclient.MysqlSettings{
		Type:          apiclient.MysqlSettingsTypeMYSQL,
		Host:          s.Endpoint.Host,
		Port:          s.Endpoint.Port,
		Username:      "root",
		Password:      &s.RootPassword,
		Database:      new(containers.MysqlDatabase),
		Version:       &version,
		ExcludeTables: []string{},
		SshTunnel:     NewDisabledSSHTunnelSettings(),
	}
}

func (s MysqlFamilyServer) NewMysqlTarget(databaseName string) apiclient.MysqlRestoreTarget {
	return apiclient.MysqlRestoreTarget{
		Type:      apiclient.MysqlRestoreTargetTypeMYSQL,
		Host:      s.Endpoint.Host,
		Port:      s.Endpoint.Port,
		Username:  "root",
		Password:  &s.RootPassword,
		Database:  databaseName,
		SshTunnel: NewDisabledSSHTunnelSettings(),
	}
}

func (s MysqlFamilyServer) NewMariadbSettings(version apiclient.MariadbVersion) apiclient.MariadbSettings {
	return apiclient.MariadbSettings{
		Type:          apiclient.MariadbSettingsTypeMARIADB,
		Host:          s.Endpoint.Host,
		Port:          s.Endpoint.Port,
		Username:      "root",
		Password:      &s.RootPassword,
		Database:      new(containers.MariadbDatabase),
		Version:       &version,
		ExcludeTables: []string{},
		SshTunnel:     NewDisabledSSHTunnelSettings(),
	}
}

func (s MysqlFamilyServer) NewMariadbTarget(databaseName string) apiclient.MariadbRestoreTarget {
	return apiclient.MariadbRestoreTarget{
		Type:      apiclient.MariadbRestoreTargetTypeMARIADB,
		Host:      s.Endpoint.Host,
		Port:      s.Endpoint.Port,
		Username:  "root",
		Password:  &s.RootPassword,
		Database:  databaseName,
		SshTunnel: NewDisabledSSHTunnelSettings(),
	}
}
