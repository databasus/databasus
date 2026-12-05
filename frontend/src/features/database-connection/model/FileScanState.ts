import type { FileScan } from '@/entities/databases';

// isStoppedByUser tells a stop by the user from a scan the form ended itself.
export interface FileScanState {
  scan: FileScan;
  isStoppedByUser: boolean;
}
