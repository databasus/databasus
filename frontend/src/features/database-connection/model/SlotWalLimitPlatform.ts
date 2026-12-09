// Where the source runs decides how its max_slot_wal_keep_size is set.
export type SlotWalLimitPlatform = 'singleServer' | 'patroni' | 'cloudNativePg' | 'cloudProvider';
