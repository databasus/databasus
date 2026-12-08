/* eslint-disable i18next/no-literal-string -- PostgreSQL, Patroni and Kubernetes commands stay verbatim in every language */
const BYTES_PER_GIGABYTE = 1024 * 1024 * 1024;

// The proposed limit is always whole gigabytes, so the setting reads the way a DBA writes it.
export const toSlotWalLimitSetting = (limitBytes: number): string =>
  `${Math.ceil(limitBytes / BYTES_PER_GIGABYTE)}GB`;

export const buildSingleServerSlotWalLimitCommand = (setting: string): string =>
  `ALTER SYSTEM SET max_slot_wal_keep_size = '${setting}';\nSELECT pg_reload_conf();`;

export const buildPatroniSlotWalLimitCommand = (setting: string): string =>
  `patronictl edit-config -p 'max_slot_wal_keep_size=${setting}'`;

export const buildCloudNativePgSlotWalLimitManifest = (setting: string): string =>
  `spec:\n  postgresql:\n    parameters:\n      max_slot_wal_keep_size: "${setting}"`;

export const PATRONI_NAME = 'Patroni';
export const CLOUDNATIVEPG_NAME = 'CloudNativePG (CNPG)';
// Three US clouds and one EU provider, so a reader in either region recognises the choice.
export const CLOUD_PROVIDER_EXAMPLES = 'Amazon RDS, Google Cloud SQL, Azure, Aiven';
