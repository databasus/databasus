import type {
  CloudLabels,
  RecoverySceneLabels,
  SceneLayout,
} from '@/pages/master-key-onboarding/lib/recoveryScene';
import {
  type DatabaseLayout,
  type DatabaseView,
  type Point,
  type ServerLayout,
  type ServerView,
  type StorageLayout,
  type StorageView,
  type TextView,
  createSvgElement,
  drawDatabase,
  drawServer,
  drawStorage,
  drawText,
  moveTo,
  paint,
} from '@/pages/master-key-onboarding/lib/sceneCanvas';

// Each cloud sits in its own region, so losing a cloud also means losing a location. The provider
// names are brands and stay untranslated.
export const CLOUDS = [
  // eslint-disable-next-line i18next/no-literal-string -- brand name
  { provider: 'AWS', region: 'america' },
  // eslint-disable-next-line i18next/no-literal-string -- brand name
  { provider: 'Hetzner', region: 'europe' },
] as const;

export interface CloudPanelLayout {
  viewBox: string;
  panel: { width: number; height: number; side: number; top: number; gap: number };
  titleY: number;
  titleSize: number;
  subtitleY: number;
  subtitleSize: number;
  // A wide panel has room for the region beside the title; a compact one moves it to the subtitle.
  isRegionInTitle: boolean;
  statusSize: number;
  storage: StorageLayout;
  server: ServerLayout;
  database: DatabaseLayout;
  keyLabelSize: number;
}

// Follows the website's recovery picture.
export const CLOUD_PANEL_LAYOUTS: Record<SceneLayout, CloudPanelLayout> = {
  wide: {
    viewBox: '0 0 784 506',
    panel: { width: 360, height: 474, side: 20, top: 16, gap: 24 },
    titleY: 36,
    titleSize: 18,
    subtitleY: 56,
    subtitleSize: 13,
    isRegionInTitle: true,
    statusSize: 13,
    storage: {
      box: { x: 18, y: 74, width: 324, height: 140 },
      fill: 'page',
      labelX: 33,
      labelSize: 13,
      labelOffset: 22,
      rowY: { database: 122, databasus: 182 },
      slotCount: 8,
      slotSize: 28,
      slotStep: 38,
    },
    server: {
      center: { x: 180, y: 278 },
      width: 176,
      height: 64,
      logoSize: 32,
      nameSize: 18,
      noteSize: 13,
    },
    database: {
      center: { x: 180, y: 400 },
      radiusX: 50,
      radiusY: 11,
      halfHeight: 26,
      nameSize: 14,
      noteSize: 13,
    },
    keyLabelSize: 12,
  },
  compact: {
    viewBox: '0 0 356 344',
    panel: { width: 168, height: 328, side: 6, top: 8, gap: 8 },
    titleY: 22,
    titleSize: 13,
    subtitleY: 37,
    subtitleSize: 9.5,
    isRegionInTitle: false,
    statusSize: 10,
    storage: {
      box: { x: 8, y: 48, width: 152, height: 100 },
      fill: 'page',
      labelX: 14,
      labelSize: 10,
      labelOffset: 15,
      rowY: { database: 80, databasus: 126 },
      slotCount: 8,
      slotSize: 14,
      slotStep: 18,
    },
    server: {
      center: { x: 84, y: 192 },
      width: 128,
      height: 44,
      logoSize: 22,
      nameSize: 14,
      noteSize: 10,
    },
    database: {
      center: { x: 84, y: 276 },
      radiusX: 38,
      radiusY: 8,
      halfHeight: 17,
      nameSize: 10,
      noteSize: 10,
    },
    keyLabelSize: 10,
  },
};

const INITIAL_COPIES = 4;

export interface CloudView {
  origin: Point;
  frame: SVGRectElement;
  content: SVGGElement;
  status: TextView;
  storage: StorageView;
  server: ServerView;
  database: DatabaseView;
}

export const offset = (origin: Point, point: Point): Point => ({
  x: origin.x + point.x,
  y: origin.y + point.y,
});

export const getServerTop = (layout: CloudPanelLayout): Point => ({
  x: layout.server.center.x,
  y: layout.server.center.y - layout.server.height / 2,
});

export const getServerBottom = (layout: CloudPanelLayout): Point => ({
  x: layout.server.center.x,
  y: layout.server.center.y + layout.server.height / 2,
});

export const getDatabaseTop = (layout: CloudPanelLayout): Point => ({
  x: layout.database.center.x,
  y: layout.database.center.y - layout.database.halfHeight - layout.database.radiusY,
});

export const drawCloudPanel = (
  parent: Element,
  layout: CloudPanelLayout,
  panelIndex: number,
  cloud: CloudLabels,
  labels: RecoverySceneLabels,
): CloudView => {
  const { panel } = layout;
  const origin = { x: panel.side + panelIndex * (panel.width + panel.gap), y: panel.top };
  const group = createSvgElement(parent, 'g');
  moveTo(group, origin);

  const frame = createSvgElement(group, 'rect', {
    width: panel.width,
    height: panel.height,
    rx: 12,
    'stroke-width': 1.5,
  });
  paint(frame, 'surface', 'border');

  const textX = layout.storage.box.x + 4;
  const title = drawText(group, { x: textX, y: layout.titleY }, cloud.title, {
    fontSize: layout.titleSize,
    role: 'content',
    maxWidth: panel.width / 2,
    isBold: true,
  });
  if (layout.isRegionInTitle) {
    const region = createSvgElement(title.element, 'tspan', {
      dx: 6,
      'font-size': layout.subtitleSize,
      'font-weight': 400,
    });
    region.textContent = `(${cloud.region})`;
    paint(region, 'muted');
  }

  drawText(
    group,
    { x: textX, y: layout.subtitleY },
    layout.isRegionInTitle ? cloud.example : `${cloud.region} · ${cloud.example}`,
    { fontSize: layout.subtitleSize, role: 'muted', maxWidth: panel.width - textX * 2 },
  );
  const status = drawText(
    group,
    { x: panel.width - layout.storage.box.x - 4, y: layout.titleY },
    '',
    {
      fontSize: layout.statusSize,
      role: 'danger',
      maxWidth: panel.width / 2 - 16,
      anchor: 'end',
    },
  );

  const content = createSvgElement(group, 'g');
  const storage = drawStorage(content, layout.storage, [{ centerX: panel.width / 2 }], {
    database: labels.databaseBackups,
    databasus: labels.databasusBackups,
  });
  for (let copy = 0; copy < INITIAL_COPIES; copy++) {
    storage.addCopy('database', 0);
    storage.addCopy('databasus', 0);
  }

  return {
    origin,
    frame,
    content,
    status,
    storage,
    server: drawServer(content, layout.server),
    database: drawDatabase(content, layout.database),
  };
};
