import type { AnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';

const SVG_NAMESPACE = 'http://www.w3.org/2000/svg';
const LOGO_PATH = '/logo.svg';

export type ThemeRole =
  | 'accent'
  | 'border'
  | 'content'
  | 'database-backup'
  | 'databasus-backup'
  | 'danger'
  | 'hover'
  | 'muted'
  | 'page'
  | 'success'
  | 'surface'
  | 'warning';

export interface Point {
  x: number;
  y: number;
}

export interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

export type BackupKind = 'database' | 'databasus';

const BACKUP_COLORS: Record<BackupKind, ThemeRole> = {
  database: 'database-backup',
  databasus: 'databasus-backup',
};

// Presentation attributes do not resolve var(), so colors go through the style, where the browser
// resolves the theme variables on every paint and a theme switch recolors a running scene.
export const paint = (element: SVGElement, fill: ThemeRole | undefined, stroke?: ThemeRole) => {
  // eslint-disable-next-line i18next/no-literal-string -- CSS value, not copy
  element.style.setProperty('fill', fill ? `var(--app-${fill})` : 'none');
  // eslint-disable-next-line i18next/no-literal-string -- CSS value, not copy
  if (stroke) element.style.setProperty('stroke', `var(--app-${stroke})`);
};

export const createSvgElement = <Tag extends keyof SVGElementTagNameMap>(
  parent: Element,
  tag: Tag,
  attributes: Record<string, string | number> = {},
): SVGElementTagNameMap[Tag] => {
  const element = document.createElementNS(SVG_NAMESPACE, tag);

  for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, String(value));

  parent.appendChild(element);

  return element;
};

export const setOpacity = (element: SVGElement, opacity: number) => {
  element.style.setProperty('opacity', String(opacity));
};

export const moveTo = (element: SVGElement, point: Point) => {
  element.setAttribute('transform', `translate(${point.x},${point.y})`);
};

// Without layout APIs, which happy-dom lacks, the width is estimated: CJK glyphs are about one em
// wide and Latin or Cyrillic glyphs a little over half an em. A label that would not fit is
// compressed to the space it has.
const fitText = (text: SVGTextElement, label: string, fontSize: number, maxWidth: number) => {
  text.removeAttribute('textLength');

  const estimatedWidth = [...label].reduce(
    (width, character) => width + (character.charCodeAt(0) > 0x2e80 ? 1 : 0.58) * fontSize,
    0,
  );

  if (estimatedWidth > maxWidth) {
    text.setAttribute('textLength', String(maxWidth));
    // eslint-disable-next-line i18next/no-literal-string -- SVG attribute value
    text.setAttribute('lengthAdjust', 'spacingAndGlyphs');
  }
};

interface TextStyle {
  fontSize: number;
  role: ThemeRole;
  maxWidth: number;
  isBold?: boolean;
  anchor?: 'start' | 'middle' | 'end';
}

export interface TextView {
  element: SVGTextElement;
  setText(label: string, role?: ThemeRole): void;
}

export const drawText = (
  parent: Element,
  position: Point,
  label: string,
  style: TextStyle,
): TextView => {
  const element = createSvgElement(parent, 'text', {
    x: position.x,
    y: position.y,
    'font-size': style.fontSize,
    'font-weight': style.isBold ? 600 : 400,
    'text-anchor': style.anchor ?? 'start',
  });

  const setText = (text: string, role: ThemeRole = style.role) => {
    element.textContent = text;
    paint(element, role);
    fitText(element, text, style.fontSize, style.maxWidth);
  };
  setText(label);

  return { element, setText };
};

export const drawCross = (parent: Element, box: Box, inset: number): SVGGElement => {
  const group = createSvgElement(parent, 'g');

  for (const [fromX, toX] of [
    [box.x + inset, box.x + box.width - inset],
    [box.x + box.width - inset, box.x + inset],
  ]) {
    const line = createSvgElement(group, 'line', {
      x1: fromX,
      y1: box.y + inset,
      x2: toX,
      y2: box.y + box.height - inset,
      'stroke-width': 2,
      'stroke-linecap': 'round',
    });
    paint(line, undefined, 'danger');
  }

  return group;
};

export interface StorageLayout {
  box: Box;
  fill: ThemeRole;
  labelX: number;
  labelSize: number;
  labelOffset: number;
  rowY: Record<BackupKind, number>;
  slotCount: number;
  slotSize: number;
  slotStep: number;
  nameY?: number;
}

export interface StorageGroup {
  centerX: number;
  name?: string;
}

export interface StorageView {
  reserveSlot(clock: AnimationClock, kind: BackupKind, groupIndex: number): Point;
  getNewestCopy(kind: BackupKind, groupIndex: number): Point;
  addCopy(kind: BackupKind, groupIndex: number): void;
}

// The rows of a storage are labelled with the kind of backup they hold, so the labels are the
// legend of the scene, as on the website's recovery picture.
export const drawStorage = (
  parent: Element,
  layout: StorageLayout,
  groups: StorageGroup[],
  labels: Record<BackupKind, string>,
): StorageView => {
  const { box } = layout;
  const frame = createSvgElement(parent, 'rect', {
    x: box.x,
    y: box.y,
    width: box.width,
    height: box.height,
    rx: 8,
    'stroke-width': 1,
  });
  paint(frame, layout.fill, 'border');

  const kinds: BackupKind[] = ['database', 'databasus'];
  for (const kind of kinds) {
    drawText(
      parent,
      { x: layout.labelX, y: layout.rowY[kind] - layout.labelOffset },
      labels[kind],
      {
        fontSize: layout.labelSize,
        role: 'muted',
        maxWidth: box.x + box.width - layout.labelX - 8,
      },
    );
  }

  const rowSpan = (layout.slotCount - 1) * layout.slotStep + layout.slotSize;
  const getSlotCenter = (kind: BackupKind, groupIndex: number, slot: number): Point => ({
    x: groups[groupIndex].centerX - rowSpan / 2 + slot * layout.slotStep + layout.slotSize / 2,
    y: layout.rowY[kind],
  });

  const drawSlot = (center: Point, role: ThemeRole) => {
    const slot = createSvgElement(parent, 'rect', {
      x: -layout.slotSize / 2,
      y: -layout.slotSize / 2,
      width: layout.slotSize,
      height: layout.slotSize,
      rx: 4,
    });
    moveTo(slot, center);
    paint(slot, role);

    return slot;
  };

  groups.forEach((group, groupIndex) => {
    for (const kind of kinds) {
      for (let slot = 0; slot < layout.slotCount; slot++) {
        drawSlot(getSlotCenter(kind, groupIndex, slot), 'hover');
      }
    }

    if (group.name && layout.nameY !== undefined) {
      drawText(parent, { x: group.centerX, y: layout.nameY }, group.name, {
        fontSize: layout.labelSize,
        role: 'content',
        maxWidth: rowSpan + 16,
        isBold: true,
        anchor: 'middle',
      });
    }
  });

  const copies = groups.map((): Record<BackupKind, SVGRectElement[]> => ({
    database: [],
    databasus: [],
  }));

  return {
    // Mirrors a retention policy: the oldest copy goes first.
    reserveSlot: (clock, kind, groupIndex) => {
      const row = copies[groupIndex][kind];
      if (row.length < layout.slotCount) return getSlotCenter(kind, groupIndex, row.length);

      const oldest = row.shift()!;
      void fadeTo(clock, oldest, 0, 0.3).then(() => oldest.remove());
      row.forEach((copy, slot) => {
        const from = getSlotCenter(kind, groupIndex, slot + 1);
        const to = getSlotCenter(kind, groupIndex, slot);
        void clock.tween({
          durationSeconds: 0.35,
          onUpdate: (progress) => moveTo(copy, { x: from.x + (to.x - from.x) * progress, y: to.y }),
        });
      });

      return getSlotCenter(kind, groupIndex, row.length);
    },
    getNewestCopy: (kind, groupIndex) =>
      getSlotCenter(kind, groupIndex, Math.max(copies[groupIndex][kind].length - 1, 0)),
    addCopy: (kind, groupIndex) => {
      const row = copies[groupIndex][kind];
      if (row.length >= layout.slotCount) return;

      row.push(drawSlot(getSlotCenter(kind, groupIndex, row.length), BACKUP_COLORS[kind]));
    },
  };
};

export interface ServerLayout {
  center: Point;
  width: number;
  height: number;
  logoSize: number;
  nameSize: number;
  noteSize: number;
}

export interface ServerView {
  group: SVGGElement;
  body: SVGGElement;
  placeholder: SVGRectElement;
  keySpot: Point;
  setNote(label: string, role: ThemeRole): void;
  setTone(role: ThemeRole): void;
}

export const drawServer = (parent: Element, layout: ServerLayout): ServerView => {
  const { center, width, height } = layout;
  const frame = { x: center.x - width / 2, y: center.y - height / 2, width, height, rx: 10 };
  const group = createSvgElement(parent, 'g');

  const placeholder = createSvgElement(group, 'rect', {
    ...frame,
    'stroke-width': 1.5,
    'stroke-dasharray': '6 4',
  });
  paint(placeholder, undefined, 'muted');

  const body = createSvgElement(group, 'g');
  const card = createSvgElement(body, 'rect', { ...frame, 'stroke-width': 1.5 });
  paint(card, 'surface', 'border');

  const contentWidth = layout.logoSize + 8 + layout.nameSize * 5.2;
  const logoX = center.x - contentWidth / 2;
  createSvgElement(body, 'image', {
    href: LOGO_PATH,
    x: logoX,
    y: center.y - layout.logoSize / 2,
    width: layout.logoSize,
    height: layout.logoSize,
  });
  drawText(
    body,
    { x: logoX + layout.logoSize + 8, y: center.y + layout.nameSize * 0.36 },
    // eslint-disable-next-line i18next/no-literal-string -- product name
    'Databasus',
    { fontSize: layout.nameSize, role: 'content', maxWidth: width, isBold: true },
  );

  const note = drawText(
    group,
    { x: center.x, y: center.y + height / 2 + layout.noteSize + 6 },
    '',
    {
      fontSize: layout.noteSize,
      role: 'muted',
      maxWidth: width + 24,
      anchor: 'middle',
    },
  );

  return {
    group,
    body,
    placeholder,
    // Clear of the logo.
    keySpot: { x: frame.x - 6, y: center.y },
    setNote: (label, role) => note.setText(label, role),
    setTone: (role) => paint(card, 'surface', role),
  };
};

export interface DatabaseLayout {
  center: Point;
  radiusX: number;
  radiusY: number;
  halfHeight: number;
  nameSize: number;
  noteSize: number;
}

export interface DatabaseView {
  group: SVGGElement;
  body: SVGGElement;
  setNote(label: string, role: ThemeRole): void;
}

export const drawDatabase = (parent: Element, layout: DatabaseLayout): DatabaseView => {
  const { center, radiusX, radiusY, halfHeight } = layout;
  const group = createSvgElement(parent, 'g');
  const body = createSvgElement(group, 'g');
  moveTo(body, center);

  const cylinder = createSvgElement(body, 'path', {
    d:
      `M${-radiusX},${-halfHeight} A${radiusX},${radiusY} 0 0 1 ${radiusX},${-halfHeight} ` +
      `L${radiusX},${halfHeight} A${radiusX},${radiusY} 0 0 1 ${-radiusX},${halfHeight} Z`,
    'stroke-width': 1.5,
  });
  paint(cylinder, 'surface', 'accent');

  for (const offsetY of [-halfHeight, halfHeight * 0.45]) {
    const ring = createSvgElement(body, 'path', {
      d: `M${-radiusX},${offsetY} A${radiusX},${radiusY} 0 0 0 ${radiusX},${offsetY}`,
      'stroke-width': 1.5,
    });
    paint(ring, undefined, 'accent');
  }

  drawText(
    body,
    { x: 0, y: layout.nameSize * 0.36 },
    // eslint-disable-next-line i18next/no-literal-string -- product name
    'PostgreSQL',
    {
      fontSize: layout.nameSize,
      role: 'content',
      maxWidth: radiusX * 2 - 8,
      isBold: true,
      anchor: 'middle',
    },
  );

  const note = drawText(
    group,
    { x: center.x, y: center.y + halfHeight + radiusY + layout.noteSize + 4 },
    '',
    { fontSize: layout.noteSize, role: 'muted', maxWidth: radiusX * 2 + 40, anchor: 'middle' },
  );

  return { group, body, setNote: (label, role) => note.setText(label, role) };
};

export interface KeyView {
  group: SVGGElement;
  label: SVGTextElement;
}

export const drawKey = (
  parent: Element,
  position: Point,
  label: string,
  labelSize: number,
): KeyView => {
  const group = createSvgElement(parent, 'g');
  moveTo(group, position);

  const bow = createSvgElement(group, 'circle', { cx: -9, cy: 0, r: 7, 'stroke-width': 2.5 });
  paint(bow, undefined, 'warning');
  const blade = createSvgElement(group, 'path', {
    // eslint-disable-next-line i18next/no-literal-string -- SVG path data
    d: 'M-2,0 H16 M9,0 V6 M14,0 V5',
    'stroke-width': 2.5,
    'stroke-linecap': 'round',
  });
  paint(blade, undefined, 'warning');

  const text = drawText(group, { x: 0, y: 22 }, label, {
    fontSize: labelSize,
    role: 'warning',
    maxWidth: 140,
    isBold: true,
    anchor: 'middle',
  });

  return { group, label: text.element };
};

// The master key is not in the Databasus backup: root admin keeps it.
export const bringKey = async (
  clock: AnimationClock,
  key: KeyView,
  from: Point,
  to: Point,
): Promise<void> => {
  setOpacity(key.group, 0);
  setOpacity(key.label, 1);
  moveTo(key.group, from);
  await fadeIn(clock, key.group, 0.3);
  await clock.tween({
    durationSeconds: 1,
    onUpdate: (progress) =>
      moveTo(key.group, {
        x: from.x + (to.x - from.x) * progress,
        y: from.y + (to.y - from.y) * progress,
      }),
  });
  await clock.tween({
    durationSeconds: 0.3,
    onUpdate: (progress) => setOpacity(key.label, 1 - progress),
  });
};

export const fadeIn = (clock: AnimationClock, element: SVGElement, durationSeconds: number) =>
  clock.tween({ durationSeconds, onUpdate: (progress) => setOpacity(element, progress) });

export const fadeTo = (
  clock: AnimationClock,
  element: SVGElement,
  opacity: number,
  durationSeconds: number,
) => {
  const from = Number(element.style.opacity || 1);

  return clock.tween({
    durationSeconds,
    onUpdate: (progress) => setOpacity(element, from + (opacity - from) * progress),
  });
};

// The path is a cubic curve computed from its end points, so the flight needs no getTotalLength
// and runs the same in every browser and in happy-dom. A mostly vertical flight eases straight in
// and out of its ends; a long sideways one arcs over the scene, as on the website.
const getFlightControls = (from: Point, to: Point): [Point, Point] => {
  const distanceX = to.x - from.x;

  if (Math.abs(distanceX) < Math.abs(to.y - from.y)) {
    const middleY = (from.y + to.y) / 2;
    return [
      { x: from.x, y: middleY },
      { x: to.x, y: middleY },
    ];
  }

  const top = Math.min(from.y, to.y) - 40;
  return [
    { x: from.x + distanceX * 0.12, y: top },
    { x: to.x - distanceX * 0.3, y: top },
  ];
};

const getPointOnCurve = (points: Point[], progress: number): Point => {
  const remaining = 1 - progress;
  const weights = [
    remaining ** 3,
    3 * remaining ** 2 * progress,
    3 * remaining * progress ** 2,
    progress ** 3,
  ];

  return points.reduce(
    (point, control, index) => ({
      x: point.x + control.x * weights[index],
      y: point.y + control.y * weights[index],
    }),
    { x: 0, y: 0 },
  );
};

export interface Flight {
  kind: BackupKind;
  from: Point;
  to: Point;
  size: number;
  durationSeconds?: number;
  delaySeconds?: number;
}

export const flyBackup = async (
  clock: AnimationClock,
  parent: Element,
  flight: Flight,
): Promise<void> => {
  const packet = createSvgElement(parent, 'rect', {
    x: -flight.size / 2,
    y: -flight.size / 2,
    width: flight.size,
    height: flight.size,
    rx: 4,
  });
  paint(packet, BACKUP_COLORS[flight.kind]);
  setOpacity(packet, 0);
  const curve = [flight.from, ...getFlightControls(flight.from, flight.to), flight.to];

  await clock.tween({
    durationSeconds: flight.durationSeconds ?? 1,
    delaySeconds: flight.delaySeconds,
    onUpdate: (progress) => {
      moveTo(packet, getPointOnCurve(curve, progress));
      setOpacity(packet, Math.min(1, progress * 8));
    },
  });

  packet.remove();
};

export const clearScene = (svg: SVGSVGElement) => {
  svg.replaceChildren();
};
