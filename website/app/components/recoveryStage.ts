import {
  createAnimationClock,
  easeIn,
  easeOut,
  type AnimationClock,
} from "./animationClock";
import {
  getRecoveryStageSize,
  type RecoveryLayout,
} from "./recoveryStageLayout";

const SVG_NS = "http://www.w3.org/2000/svg";

const COLOR = {
  text: "#ffffff",
  muted: "#9ca3af",
  ok: "#22c55e",
  bad: "#ef4444",
  step: "#60a5fa",
  backup: "#3b82f6",
};

export interface RecoveryStageLabels {
  backupsIn: string;
  databasusServer: string;
  databaseServer: string;
  yourDatabase: string;
  lost: string;
  newServer: string;
  databasusIsBack: string;
  newDatabase: string;
  databaseIsBack: string;
  unavailable: string;
  backOnline: string;
}

export interface RecoveryCloud {
  id: string;
  title: string;
  region: string;
  example: string;
  storageName: string;
}

export type RescueServerState = "none" | "new" | "running";

export interface RecoveryScene {
  homeId: string;
  rescueId: string;
  isHomeLost: boolean;
  rescueServer: RescueServerState;
}

export interface RecoveryStage {
  showScene(scene: RecoveryScene): void;
  backUpDatabase(cloudId: string): Promise<void>;
  loseCloud(cloudId: string): Promise<void>;
  returnCloud(cloudId: string): Promise<void>;
  buildServer(cloudId: string): Promise<void>;
  restoreDatabasus(cloudId: string): Promise<void>;
  restoreDatabase(cloudId: string): Promise<void>;
  stop(): void;
}

interface Point {
  x: number;
  y: number;
}

interface Box extends Point {
  width: number;
  height: number;
}

interface Square extends Point {
  node: SVGRectElement;
}

interface Cross {
  lines: SVGLineElement[];
  length: number;
}

interface ServerRow {
  divider: SVGLineElement;
  label: SVGTextElement;
}

interface Panel extends Point {
  background: SVGRectElement;
  statusWidth: number;
  content: SVGGElement;
  copyLayer: SVGGElement;
  copies: Square[];
  status: SVGTextElement;
  cross: Cross;
  databasusRow: ServerRow;
  databaseRow: ServerRow;
  serverOutline: SVGRectElement;
  serverBody: SVGGElement;
  serverNote: SVGTextElement;
  databaseBody: SVGGElement;
  databaseCard: SVGPathElement;
  databaseLiquid: SVGRectElement;
  databaseNote: SVGTextElement;
}

type RowState = "hidden" | "running" | "new";

type Cylinder = RecoveryLayout["database"];

const INITIAL_COPIES = 3;

let stageCount = 0;

function createNode<K extends keyof SVGElementTagNameMap>(
  tag: K,
  attributes: Record<string, string | number>,
  parent?: Element,
): SVGElementTagNameMap[K] {
  const node = document.createElementNS(SVG_NS, tag);
  Object.entries(attributes).forEach(([name, value]) =>
    node.setAttribute(name, String(value)),
  );
  if (parent) parent.appendChild(node);

  return node;
}

function addText(
  parent: Element,
  point: Point,
  value: string,
  attributes: Record<string, string | number>,
  color = COLOR.text,
): SVGTextElement {
  const node = createNode(
    "text",
    { x: point.x, y: point.y, fill: color, ...attributes },
    parent,
  );
  node.textContent = value;

  return node;
}

// Translations differ in length, so a label that does not fit its place is set in a smaller size.
function fitText(node: SVGTextElement, maxWidth: number) {
  const baseSize = Number(
    node.dataset.baseSize ?? node.getAttribute("font-size"),
  );
  node.dataset.baseSize = String(baseSize);
  node.setAttribute("font-size", String(baseSize));

  const width = node.getComputedTextLength();
  if (width > maxWidth) {
    node.setAttribute("font-size", String((baseSize * maxWidth) / width));
  }
}

function translate(node: SVGElement, point: Point) {
  node.setAttribute("transform", `translate(${point.x},${point.y})`);
}

function getOpacity(node: SVGElement): number {
  const opacity = parseFloat(node.style.opacity);

  return Number.isNaN(opacity) ? 1 : opacity;
}

function cylinderPath({ radiusX, radiusY, halfHeight }: Cylinder): string {
  return (
    `M${-radiusX},${-halfHeight} A${radiusX},${radiusY} 0 0 1 ${radiusX},${-halfHeight} ` +
    `L${radiusX},${halfHeight} A${radiusX},${radiusY} 0 0 1 ${-radiusX},${halfHeight} Z`
  );
}

function ringPath({ radiusX, radiusY }: Cylinder, offsetY: number): string {
  return `M${-radiusX},${offsetY} A${radiusX},${radiusY} 0 0 0 ${radiusX},${offsetY}`;
}

function flightPath(from: Point, to: Point, layout: RecoveryLayout): string {
  const distanceX = to.x - from.x;
  if (Math.abs(distanceX) < layout.panel.width / 2) {
    const middleY = (from.y + to.y) / 2;
    return `M${from.x},${from.y} C${from.x},${middleY} ${to.x},${middleY} ${to.x},${to.y}`;
  }

  const top = Math.min(from.y, to.y) - layout.stage.arcLift;

  return `M${from.x},${from.y} C${from.x + distanceX * 0.12},${top} ${to.x - distanceX * 0.3},${top} ${to.x},${to.y}`;
}

export function createRecoveryStage(
  mount: HTMLElement,
  clouds: RecoveryCloud[],
  labels: RecoveryStageLabels,
  layout: RecoveryLayout,
): RecoveryStage {
  let clock: AnimationClock = createAnimationClock();
  const clipId = `recovery-cylinder-${++stageCount}`;
  const view = getRecoveryStageSize(layout, clouds.length);
  const cylinder = layout.database;
  const cylinderFullHeight = 2 * (cylinder.halfHeight + cylinder.radiusY) + 2;
  const innerWidth = layout.panel.width - 2 * layout.panel.padding;
  const serverCenter = { x: layout.panel.width / 2, y: layout.server.y };
  const databaseCenter = { x: layout.panel.width / 2, y: layout.database.y };
  const slotSize = layout.slots.size;
  const slotsLeft =
    (layout.panel.width -
      ((layout.slots.count - 1) * layout.slots.step + slotSize)) /
    2;

  const svg = createNode("svg", {
    viewBox: `0 0 ${view.width} ${view.height}`,
    width: "100%",
    "font-family": "inherit",
    "aria-hidden": "true",
  });
  svg.style.display = "block";
  svg.style.overflow = "visible";
  svg.style.userSelect = "none";
  mount.appendChild(svg);

  createNode("defs", {}, svg).innerHTML =
    `<clipPath id="${clipId}"><path d="${cylinderPath(cylinder)}"/></clipPath>`;

  const layers = {
    panels: createNode("g", {}, svg),
    trails: createNode("g", {}, svg),
    flyers: createNode("g", {}, svg),
  };
  const panels: Record<string, Panel> = {};

  function fade(node: SVGElement, opacity: number, duration = 0.4) {
    const from = getOpacity(node);

    return clock.tween({
      duration,
      ease: easeOut,
      onUpdate: (progress) => {
        node.style.opacity = String(from + (opacity - from) * progress);
      },
    });
  }

  function setNote(node: SVGTextElement, value: string, color = COLOR.muted) {
    node.textContent = value;
    node.setAttribute("fill", color);
    fitText(node, innerWidth);
  }

  const slotX = (index: number) =>
    slotsLeft + index * layout.slots.step + slotSize / 2;

  function createSquare(parent: Element, point: Point): Square {
    const node = createNode(
      "rect",
      {
        x: -slotSize / 2,
        y: -slotSize / 2,
        width: slotSize,
        height: slotSize,
        rx: 5,
        fill: COLOR.backup,
      },
      parent,
    );
    translate(node, point);

    return { node, ...point };
  }

  function createCross(parent: Element, box: Box): Cross {
    const length = Math.hypot(box.width, box.height);
    const ends = [
      [box.x, box.y, box.x + box.width, box.y + box.height],
      [box.x + box.width, box.y, box.x, box.y + box.height],
    ];
    const lines = ends.map(([x1, y1, x2, y2]) =>
      createNode(
        "line",
        {
          x1,
          y1,
          x2,
          y2,
          stroke: COLOR.bad,
          "stroke-width": 3,
          "stroke-linecap": "round",
          "stroke-dasharray": length,
          "stroke-dashoffset": length,
          opacity: 0.75,
        },
        parent,
      ),
    );

    return { lines, length };
  }

  function drawCross(cross: Cross, isShown: boolean, duration: number) {
    return Promise.all(
      cross.lines.map((line, order) => {
        const from = parseFloat(line.getAttribute("stroke-dashoffset") ?? "0");
        const to = isShown ? 0 : cross.length;

        return clock.tween({
          duration,
          delay: isShown ? order * 0.16 : 0,
          ease: easeIn,
          onUpdate: (progress) =>
            line.setAttribute(
              "stroke-dashoffset",
              String(from + (to - from) * progress),
            ),
        });
      }),
    );
  }

  function buildServer(parent: Element, noteLayer: Element) {
    const server = createNode("g", {}, parent);
    translate(server, serverCenter);

    const { width, height, logoSize, logoInset, nameSize } = layout.server;
    const card = {
      x: -width / 2,
      y: -height / 2,
      width,
      height,
      rx: 10,
      "stroke-width": 1.5,
    };
    const outline = createNode(
      "rect",
      { ...card, fill: "none", stroke: COLOR.step, "stroke-dasharray": "6 5" },
      server,
    );
    outline.style.opacity = "0";

    const body = createNode("g", {}, server);
    body.style.opacity = "0";
    createNode(
      "rect",
      { ...card, fill: "#151a24", stroke: COLOR.backup },
      body,
    );
    const logoX = -width / 2 + logoInset;
    createNode(
      "image",
      {
        href: "/logo.svg",
        x: logoX,
        y: -logoSize / 2,
        width: logoSize,
        height: logoSize,
      },
      body,
    );
    addText(
      body,
      { x: logoX + logoSize * 1.25, y: nameSize / 3 },
      "Databasus",
      { "font-size": nameSize, "font-weight": 600 },
    );

    const note = addText(
      noteLayer,
      {
        x: serverCenter.x,
        y: serverCenter.y + height / 2 + layout.server.noteOffset,
      },
      "",
      { "font-size": layout.noteSize, "text-anchor": "middle" },
    );

    return { outline, body, note };
  }

  function buildDatabase(parent: Element, noteLayer: Element) {
    const database = createNode("g", {}, parent);
    translate(database, databaseCenter);

    const body = createNode("g", {}, database);
    body.style.opacity = "0";
    const card = createNode(
      "path",
      {
        d: cylinderPath(cylinder),
        fill: "#1e3a8a55",
        stroke: COLOR.backup,
        "stroke-width": 1.5,
      },
      body,
    );
    const clipped = createNode("g", { "clip-path": `url(#${clipId})` }, body);
    const liquid = createNode(
      "rect",
      {
        x: -cylinder.radiusX,
        y: cylinderFullHeight / 2,
        width: cylinder.radiusX * 2,
        height: 0,
        fill: COLOR.backup,
        opacity: 0.55,
      },
      clipped,
    );
    [-1, -0.3, 0.38].forEach((share) =>
      createNode(
        "path",
        {
          d: ringPath(cylinder, share * cylinder.halfHeight),
          fill: "none",
          stroke: COLOR.backup,
          "stroke-width": 1,
          opacity: 0.6,
        },
        body,
      ),
    );
    addText(body, { x: 0, y: cylinder.nameSize * 0.43 }, "PostgreSQL", {
      "font-size": cylinder.nameSize,
      "font-weight": 600,
      "text-anchor": "middle",
    });

    const note = addText(
      noteLayer,
      {
        x: databaseCenter.x,
        y:
          databaseCenter.y +
          cylinder.halfHeight +
          cylinder.radiusY +
          cylinder.noteOffset,
      },
      "",
      { "font-size": layout.noteSize, "text-anchor": "middle" },
    );

    return { body, card, liquid, note };
  }

  function buildPanel(cloud: RecoveryCloud, index: number) {
    const origin = {
      x: layout.stage.side + index * (layout.panel.width + layout.stage.gap),
      y: layout.stage.top,
    };
    const group = createNode("g", {}, layers.panels);
    translate(group, origin);

    const background = createNode(
      "rect",
      {
        width: layout.panel.width,
        height: layout.panel.height,
        rx: layout.panel.radius,
        fill: "#ffffff06",
        stroke: "#ffffff20",
        "stroke-width": 1.5,
      },
      group,
    );
    const { padding } = layout.panel;
    const header = layout.header;
    const title = addText(
      group,
      { x: padding, y: header.titleY },
      cloud.title,
      { "font-size": header.titleSize, "font-weight": 600 },
    );
    if (header.isRegionInTitle) {
      const region = createNode(
        "tspan",
        {
          dx: 6,
          dy: -(header.titleSize - header.regionSize) * 0.4,
          "font-size": header.regionSize,
          "font-weight": 400,
          fill: COLOR.muted,
        },
        title,
      );
      region.textContent = `(${cloud.region})`;
    }
    fitText(title, innerWidth);

    const subtitle = addText(
      group,
      { x: padding, y: header.subtitleY },
      header.isRegionInTitle
        ? cloud.example
        : `${cloud.region} · ${cloud.example}`,
      { "font-size": header.subtitleSize },
      COLOR.muted,
    );
    fitText(subtitle, innerWidth);

    const status = addText(
      group,
      { x: layout.panel.width - padding, y: header.titleY - 1 },
      "",
      { "font-size": header.statusSize, "text-anchor": "end" },
    );

    const content = createNode("g", {}, group);
    buildRow(
      content,
      layout.rows.storageY,
      labels.backupsIn.replace("{storage}", cloud.storageName),
    );
    for (let index = 0; index < layout.slots.count; index++) {
      createNode(
        "rect",
        {
          x: slotX(index) - slotSize / 2,
          y: layout.slots.y - slotSize / 2,
          width: slotSize,
          height: slotSize,
          rx: 5,
          fill: "#ffffff10",
        },
        content,
      );
    }

    const databasusRow = buildRow(
      content,
      layout.rows.databasusY,
      labels.databasusServer,
    );
    const databaseRow = buildRow(
      content,
      layout.rows.databaseY,
      labels.databaseServer,
    );
    const server = buildServer(content, group);
    const database = buildDatabase(content, group);
    const copyLayer = createNode("g", {}, content);

    const panel: Panel = {
      ...origin,
      background,
      content,
      copyLayer,
      copies: [],
      status,
      statusWidth: innerWidth - title.getComputedTextLength() - 8,
      cross: createCross(group, {
        x: padding + 10,
        y: layout.rows.storageY + 38,
        width: layout.panel.width - 2 * (padding + 10),
        height: layout.panel.height - layout.rows.storageY - 62,
      }),
      databasusRow,
      databaseRow,
      serverOutline: server.outline,
      serverBody: server.body,
      serverNote: server.note,
      databaseBody: database.body,
      databaseCard: database.card,
      databaseLiquid: database.liquid,
      databaseNote: database.note,
    };
    setRowState(databasusRow, "hidden");
    setRowState(databaseRow, "hidden");

    panels[cloud.id] = panel;
  }

  function buildRow(parent: Element, y: number, label: string): ServerRow {
    const divider = createNode(
      "line",
      { x1: 0, y1: y, x2: layout.panel.width, y2: y, stroke: "#ffffff20" },
      parent,
    );
    const labelNode = addText(
      parent,
      { x: layout.panel.padding, y: y + layout.rows.labelOffset },
      label,
      { "font-size": layout.rows.labelSize },
      COLOR.muted,
    );
    fitText(labelNode, innerWidth);

    return { divider, label: labelNode };
  }

  function setRowState(row: ServerRow, state: RowState) {
    const opacity = state === "hidden" ? "0" : "1";

    row.label.setAttribute("fill", state === "new" ? COLOR.step : COLOR.muted);
    row.divider.style.opacity = opacity;
    row.label.style.opacity = opacity;
  }

  function showNewRow(row: ServerRow) {
    setRowState(row, "new");
    row.divider.style.opacity = "0";
    row.label.style.opacity = "0";
    fade(row.divider, 1, 0.4);

    return fade(row.label, 1, 0.4);
  }

  function setDatabaseLevel(panel: Panel, fraction: number, duration = 0.5) {
    const fromHeight = parseFloat(
      panel.databaseLiquid.getAttribute("height") ?? "0",
    );
    const toHeight = cylinderFullHeight * fraction;
    const apply = (height: number) => {
      panel.databaseLiquid.setAttribute("height", String(height));
      panel.databaseLiquid.setAttribute(
        "y",
        String(cylinderFullHeight / 2 - height),
      );
    };

    if (duration === 0) {
      apply(toHeight);
      return Promise.resolve();
    }

    return clock.tween({
      duration,
      ease: easeOut,
      onUpdate: (progress) =>
        apply(fromHeight + (toHeight - fromHeight) * progress),
    });
  }

  const absolute = (panel: Panel, point: Point): Point => ({
    x: panel.x + point.x,
    y: panel.y + point.y,
  });

  const slotPoint = (panel: Panel, index: number) =>
    absolute(panel, { x: slotX(index), y: layout.slots.y });

  const newestCopyPoint = (panel: Panel) =>
    slotPoint(panel, panel.copies.length - 1);

  const serverTop = (panel: Panel) =>
    absolute(panel, {
      x: serverCenter.x,
      y: serverCenter.y - layout.server.height / 2,
    });

  const serverBottom = (panel: Panel) =>
    absolute(panel, {
      x: serverCenter.x,
      y: serverCenter.y + layout.server.height / 2,
    });

  const databaseTop = (panel: Panel) =>
    absolute(panel, {
      x: databaseCenter.x,
      y: databaseCenter.y - cylinder.halfHeight - cylinder.radiusY,
    });

  function fly(from: Point, to: Point, duration: number, delay = 0) {
    const path = createNode(
      "path",
      {
        d: flightPath(from, to, layout),
        fill: "none",
        stroke: COLOR.backup,
        "stroke-width": 2,
        "stroke-linecap": "round",
        opacity: 0.5,
      },
      layers.trails,
    );
    const length = path.getTotalLength();
    const tail = Math.min(90, length * 0.5);
    path.setAttribute("stroke-dasharray", `${tail} ${length + tail}`);
    path.setAttribute("stroke-dashoffset", String(tail));

    const square = createSquare(layers.flyers, from);
    square.node.style.opacity = "0";

    return clock
      .tween({
        duration,
        delay,
        onUpdate: (progress) => {
          translate(square.node, path.getPointAtLength(progress * length));
          square.node.style.opacity = String(Math.min(1, progress * 8));
          path.setAttribute(
            "stroke-dashoffset",
            String(tail - progress * length),
          );
        },
      })
      .then(() => {
        square.node.remove();
        path.remove();
      });
  }

  function highlight(node: SVGElement) {
    node.style.opacity = "0.55";
    return fade(node, 1, 0.35);
  }

  function setStatus(panel: Panel, value: string, color = COLOR.muted) {
    panel.status.textContent = value;
    panel.status.setAttribute("fill", color);
    fitText(panel.status, panel.statusWidth);
  }

  function addCopy(panel: Panel) {
    panel.copies.push(
      createSquare(panel.copyLayer, {
        x: slotX(panel.copies.length),
        y: layout.slots.y,
      }),
    );
  }

  // A full row drops its oldest copy, the way a retention policy does, and returns the slot that became free.
  function makeRoomForCopy(panel: Panel): number {
    if (panel.copies.length < layout.slots.count) return panel.copies.length;

    const oldest = panel.copies.shift();
    if (oldest) fade(oldest.node, 0, 0.3).then(() => oldest.node.remove());

    panel.copies.forEach((square, index) => {
      const fromX = square.x;
      const toX = slotX(index);
      square.x = toX;
      clock.tween({
        duration: 0.35,
        ease: easeOut,
        onUpdate: (progress) =>
          translate(square.node, {
            x: fromX + (toX - fromX) * progress,
            y: square.y,
          }),
      });
    });

    return panel.copies.length;
  }

  function resetCopies(panel: Panel) {
    const count = Math.min(
      layout.slots.count,
      Math.max(INITIAL_COPIES, panel.copies.length),
    );
    panel.copyLayer.replaceChildren();
    panel.copies = [];
    for (let copy = 0; copy < count; copy++) addCopy(panel);
  }

  function showCloudLost(panel: Panel, isLost: boolean) {
    panel.background.setAttribute("stroke", isLost ? "#ef444466" : "#ffffff20");
    panel.background.setAttribute("fill", isLost ? "#ef444408" : "#ffffff06");
    panel.content.style.filter = isLost ? "grayscale(1)" : "none";
    panel.content.style.opacity = isLost ? "0.35" : "1";
    panel.cross.lines.forEach((line) =>
      line.setAttribute(
        "stroke-dashoffset",
        isLost ? "0" : String(panel.cross.length),
      ),
    );
    setStatus(panel, isLost ? labels.unavailable : "", COLOR.bad);
  }

  function showServer(panel: Panel, state: RescueServerState) {
    setRowState(panel.databasusRow, state === "none" ? "hidden" : state);
    panel.serverOutline.style.opacity = state === "new" ? "1" : "0";
    panel.serverBody.style.opacity = state === "running" ? "1" : "0";
    setNote(
      panel.serverNote,
      state === "new" ? labels.newServer : "",
      COLOR.step,
    );
  }

  function showDatabase(panel: Panel, isShown: boolean) {
    setRowState(panel.databaseRow, isShown ? "running" : "hidden");
    panel.databaseBody.style.opacity = isShown ? "1" : "0";
    panel.databaseCard.setAttribute("stroke-dasharray", "none");
    setDatabaseLevel(panel, isShown ? 1 : 0, 0);
    setNote(panel.databaseNote, isShown ? labels.yourDatabase : "");
  }

  clouds.forEach(buildPanel);

  return {
    showScene({ homeId, rescueId, isHomeLost, rescueServer }) {
      clock.stop();
      clock = createAnimationClock();
      layers.trails.replaceChildren();
      layers.flyers.replaceChildren();

      Object.values(panels).forEach((panel) => {
        resetCopies(panel);
        showCloudLost(panel, false);
        showServer(panel, "none");
        showDatabase(panel, false);
      });

      const home = panels[homeId];
      showCloudLost(home, isHomeLost);
      showServer(home, "running");
      showDatabase(home, true);
      if (isHomeLost) {
        setNote(home.serverNote, labels.lost, COLOR.bad);
        setNote(home.databaseNote, labels.lost, COLOR.bad);
      }

      showServer(panels[rescueId], rescueServer);
    },

    async backUpDatabase(cloudId) {
      const host = panels[cloudId];
      await fly(databaseTop(host), serverBottom(host), 0.5);
      highlight(host.serverBody);

      const from = serverTop(host);
      const flights = Object.values(panels).map((panel, order) => {
        const to = slotPoint(panel, makeRoomForCopy(panel));
        const duration = 0.7 + Math.abs(to.x - from.x) / 1300;

        return fly(from, to, duration, order * 0.08).then(() => addCopy(panel));
      });
      await Promise.all(flights);
    },

    async loseCloud(cloudId) {
      const panel = panels[cloudId];
      panel.background.setAttribute("stroke", "#ef444466");
      panel.background.setAttribute("fill", "#ef444408");
      panel.content.style.filter = "grayscale(1)";
      fade(panel.content, 0.35, 0.5);
      drawCross(panel.cross, true, 0.35);
      setStatus(panel, labels.unavailable, COLOR.bad);
      setNote(panel.serverNote, labels.lost, COLOR.bad);
      setNote(panel.databaseNote, labels.lost, COLOR.bad);
      await clock.wait(0.9);
    },

    // The storage of a returned cloud still holds its copies. The server and the database that ran there are gone.
    async returnCloud(cloudId) {
      const panel = panels[cloudId];
      panel.serverBody.style.opacity = "0";
      panel.databaseBody.style.opacity = "0";
      setNote(panel.serverNote, "");
      setNote(panel.databaseNote, "");
      setRowState(panel.databasusRow, "hidden");
      setRowState(panel.databaseRow, "hidden");

      panel.background.setAttribute("stroke", "#ffffff20");
      panel.background.setAttribute("fill", "#ffffff06");
      panel.content.style.filter = "none";
      drawCross(panel.cross, false, 0.3);
      fade(panel.content, 1, 0.5);
      setStatus(panel, labels.backOnline, COLOR.ok);
      await clock.wait(1.8);
      setStatus(panel, "");
    },

    async buildServer(cloudId) {
      const panel = panels[cloudId];
      showNewRow(panel.databasusRow);
      fade(panel.serverOutline, 1, 0.4);
      setNote(panel.serverNote, labels.newServer, COLOR.step);
      await clock.wait(1.2);
    },

    async restoreDatabasus(cloudId) {
      const panel = panels[cloudId];
      await fly(newestCopyPoint(panel), serverTop(panel), 0.9);

      setRowState(panel.databasusRow, "running");
      await fade(panel.serverBody, 1, 0.5);
      panel.serverOutline.style.opacity = "0";
      setNote(panel.serverNote, labels.databasusIsBack, COLOR.ok);
      await clock.wait(1.6);
      setNote(panel.serverNote, "");
    },

    async restoreDatabase(cloudId) {
      const panel = panels[cloudId];
      const streamLength = 3;

      await setDatabaseLevel(panel, 0, 0);
      panel.databaseCard.setAttribute("stroke-dasharray", "6 5");
      showNewRow(panel.databaseRow);
      fade(panel.databaseBody, 1, 0.4);
      setNote(panel.databaseNote, labels.newDatabase, COLOR.step);
      await clock.wait(0.8);

      const from = newestCopyPoint(panel);
      const stream = Array.from({ length: streamLength }, (_, order) =>
        fly(from, serverTop(panel), 0.7, order * 0.28)
          .then(() => fly(serverBottom(panel), databaseTop(panel), 0.45))
          .then(() => setDatabaseLevel(panel, (order + 1) / streamLength)),
      );
      await Promise.all(stream);

      panel.databaseCard.setAttribute("stroke-dasharray", "none");
      setRowState(panel.databaseRow, "running");
      setNote(panel.databaseNote, labels.databaseIsBack, COLOR.ok);
      await clock.wait(1.5);
      setNote(panel.databaseNote, labels.yourDatabase);
    },

    stop() {
      clock.stop();
      svg.remove();
    },
  };
}
