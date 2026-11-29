export interface RecoveryLayout {
  stage: {
    side: number;
    top: number;
    bottom: number;
    gap: number;
    arcLift: number;
  };
  panel: { width: number; height: number; padding: number; radius: number };
  header: {
    titleY: number;
    titleSize: number;
    subtitleY: number;
    subtitleSize: number;
    isRegionInTitle: boolean;
    regionSize: number;
    statusSize: number;
  };
  rows: {
    storageY: number;
    databasusY: number;
    databaseY: number;
    labelOffset: number;
    labelSize: number;
  };
  slots: { count: number; size: number; step: number; y: number };
  server: {
    y: number;
    width: number;
    height: number;
    logoSize: number;
    logoInset: number;
    nameSize: number;
    noteOffset: number;
  };
  database: {
    y: number;
    radiusX: number;
    radiusY: number;
    halfHeight: number;
    nameSize: number;
    noteOffset: number;
  };
  noteSize: number;
}

export const WIDE_RECOVERY_LAYOUT: RecoveryLayout = {
  stage: { side: 20, top: 20, bottom: 20, gap: 24, arcLift: 110 },
  panel: { width: 360, height: 468, padding: 22, radius: 12 },
  header: {
    titleY: 38,
    titleSize: 20,
    subtitleY: 58,
    subtitleSize: 14,
    isRegionInTitle: true,
    regionSize: 15,
    statusSize: 14,
  },
  rows: {
    storageY: 76,
    databasusY: 178,
    databaseY: 316,
    labelOffset: 26,
    labelSize: 14,
  },
  slots: { count: 6, size: 28, step: 42, y: 140 },
  server: {
    y: 250,
    width: 176,
    height: 64,
    logoSize: 32,
    logoInset: 16,
    nameSize: 18,
    noteOffset: 19,
  },
  database: {
    y: 392,
    radiusX: 50,
    radiusY: 11,
    halfHeight: 26,
    nameSize: 14,
    noteOffset: 20,
  },
  noteSize: 13,
};

// Phones keep both clouds side by side, so the panels are narrower and the type is set for a scale close to 1:1.
export const COMPACT_RECOVERY_LAYOUT: RecoveryLayout = {
  stage: { side: 6, top: 8, bottom: 8, gap: 8, arcLift: 50 },
  panel: { width: 168, height: 306, padding: 12, radius: 10 },
  header: {
    titleY: 25,
    titleSize: 15,
    subtitleY: 41,
    subtitleSize: 10.5,
    isRegionInTitle: false,
    regionSize: 10.5,
    statusSize: 10.5,
  },
  rows: {
    storageY: 52,
    databasusY: 112,
    databaseY: 206,
    labelOffset: 18,
    labelSize: 11,
  },
  slots: { count: 4, size: 20, step: 30, y: 88 },
  server: {
    y: 156,
    width: 128,
    height: 44,
    logoSize: 24,
    logoInset: 12,
    nameSize: 15,
    noteOffset: 14,
  },
  database: {
    y: 260,
    radiusX: 40,
    radiusY: 8,
    halfHeight: 16,
    nameSize: 11,
    noteOffset: 14,
  },
  noteSize: 11,
};

export function getRecoveryStageSize(
  layout: RecoveryLayout,
  cloudCount: number,
) {
  const { stage, panel } = layout;

  return {
    width:
      stage.side * 2 + cloudCount * panel.width + (cloudCount - 1) * stage.gap,
    height: stage.top + panel.height + stage.bottom,
  };
}
