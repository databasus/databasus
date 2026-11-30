import type { AnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';
import {
  type CreateRecoveryScene,
  type RecoverySceneLabels,
  playStage,
} from '@/pages/master-key-onboarding/lib/recoveryScene';
import {
  type BackupKind,
  type DatabaseLayout,
  type ServerLayout,
  type ServerView,
  type StorageLayout,
  type StorageView,
  type KeyView,
  type TextView,
  type ThemeRole,
  bringKey,
  clearScene,
  createSvgElement,
  drawCross,
  drawDatabase,
  drawKey,
  drawServer,
  drawStorage,
  drawText,
  fadeIn,
  fadeTo,
  flyBackup,
  moveTo,
  paint,
  setOpacity,
} from '@/pages/master-key-onboarding/lib/sceneCanvas';

const STAGE_BUDGET_SECONDS = [4.4, 4.2, 3.8, 4.2, 3.6];

const WIDTH = 400;
const HEIGHT = 484;
const CENTER_X = WIDTH / 2;

const STORAGE_TITLE_Y = 42;

const STORAGE: StorageLayout = {
  box: { x: 20, y: 16, width: 360, height: 178 },
  fill: 'page',
  labelX: 38,
  labelSize: 13,
  labelOffset: 22,
  rowY: { database: 96, databasus: 156 },
  slotCount: 8,
  slotSize: 28,
  slotStep: 42,
};

const SERVER_CARD = { x: 80, y: 226, width: 240, height: 116 };
const SERVER_CARD_TITLE_Y = SERVER_CARD.y + 24;

const DATABASUS: ServerLayout = {
  center: { x: CENTER_X, y: 300 },
  width: 176,
  height: 56,
  logoSize: 30,
  nameSize: 17,
  noteSize: 13,
};

const DATABASE: DatabaseLayout = {
  center: { x: CENTER_X, y: 414 },
  radiusX: 50,
  radiusY: 11,
  halfHeight: 26,
  nameSize: 14,
  noteSize: 13,
};

const KEY_LABEL_SIZE = 12;

const INITIAL_COPIES = 2;

type ServerCardState = 'running' | 'lost' | 'new' | 'restored';

interface ServerCardView {
  group: SVGGElement;
  status: TextView;
  databasus: ServerView;
  setState(state: ServerCardState): void;
}

// Databasus runs inside a server, so losing the server takes Databasus with it while the database,
// which runs elsewhere, stays up.
const drawServerCard = (parent: Element, labels: RecoverySceneLabels): ServerCardView => {
  const group = createSvgElement(parent, 'g');

  const frame = createSvgElement(group, 'rect', { ...SERVER_CARD, rx: 12, 'stroke-width': 1.5 });

  drawText(group, { x: SERVER_CARD.x + 16, y: SERVER_CARD_TITLE_Y }, labels.server, {
    fontSize: 13,
    role: 'content',
    maxWidth: SERVER_CARD.width / 2 - 16,
    isBold: true,
  });
  const status = drawText(
    group,
    { x: SERVER_CARD.x + SERVER_CARD.width - 16, y: SERVER_CARD_TITLE_Y },
    '',
    { fontSize: 13, role: 'muted', maxWidth: SERVER_CARD.width / 2 - 16, anchor: 'end' },
  );

  const databasus = drawServer(group, DATABASUS);
  setOpacity(databasus.placeholder, 0);

  const cross = drawCross(group, SERVER_CARD, 6);

  const setState = (state: ServerCardState) => {
    const isNew = state === 'new';
    if (isNew) {
      // eslint-disable-next-line i18next/no-literal-string -- SVG dash pattern
      frame.setAttribute('stroke-dasharray', '6 4');
    } else {
      frame.removeAttribute('stroke-dasharray');
    }

    const tones: Record<ServerCardState, ThemeRole> = {
      running: 'border',
      lost: 'danger',
      new: 'muted',
      restored: 'success',
    };
    paint(frame, 'surface', tones[state]);

    const notes: Record<ServerCardState, [string, ThemeRole]> = {
      running: ['', 'muted'],
      lost: [labels.serverLost, 'danger'],
      new: [labels.newServer, 'muted'],
      restored: [labels.serverRestored, 'success'],
    };
    status.setText(...notes[state]);
    setOpacity(status.element, 1);

    setOpacity(cross, state === 'lost' ? 1 : 0);
    setOpacity(databasus.body, isNew ? 0 : 1);
    if (state !== 'lost') setOpacity(databasus.group, 1);
  };
  setState('running');

  return { group, status, databasus, setState };
};

const databasusTop = { x: CENTER_X, y: DATABASUS.center.y - DATABASUS.height / 2 };
const databasusBottom = { x: CENTER_X, y: DATABASUS.center.y + DATABASUS.height / 2 };
const databaseTop = {
  x: CENTER_X,
  y: DATABASE.center.y - DATABASE.halfHeight - DATABASE.radiusY,
};

// The key starts beside the database, the one free corner of the scene.
const keyStart = { x: WIDTH - 56, y: DATABASE.center.y };

// Follows the website's recovery picture. The scene is drawn once and every pass continues from
// where the previous one ended, so the storage keeps its copies and nothing jumps between passes.
export const createServerLossScene: CreateRecoveryScene = (svg, labels) => {
  let flights: SVGGElement;
  let storage: StorageView;
  let key: KeyView;
  let currentServer: ServerCardView;
  let spareServer: ServerCardView;

  const draw = () => {
    clearScene(svg);
    const scene = createSvgElement(svg, 'g');

    storage = drawStorage(scene, STORAGE, [{ centerX: CENTER_X }], {
      database: labels.databaseBackups,
      databasus: labels.databasusBackups,
    });
    drawText(scene, { x: STORAGE.labelX, y: STORAGE_TITLE_Y }, labels.storages, {
      fontSize: 15,
      role: 'content',
      maxWidth: STORAGE.box.width - 36,
      isBold: true,
    });
    for (let copy = 0; copy < INITIAL_COPIES; copy++) {
      storage.addCopy('database', 0);
      storage.addCopy('databasus', 0);
    }

    currentServer = drawServerCard(scene, labels);
    spareServer = drawServerCard(scene, labels);
    spareServer.setState('new');
    setOpacity(spareServer.group, 0);

    const database = drawDatabase(scene, DATABASE);
    database.setNote(labels.databaseRunning, 'success');

    key = drawKey(scene, keyStart, labels.masterKey, KEY_LABEL_SIZE);
    setOpacity(key.group, 0);

    flights = createSvgElement(svg, 'g');
  };

  const sendCopy = async (clock: AnimationClock, kind: BackupKind) => {
    if (kind === 'database') {
      await flyBackup(clock, flights, {
        kind,
        from: databaseTop,
        to: databasusBottom,
        size: STORAGE.slotSize,
        durationSeconds: 0.6,
      });
    }

    await flyBackup(clock, flights, {
      kind,
      from: databasusTop,
      to: storage.reserveSlot(clock, kind, 0),
      size: STORAGE.slotSize,
    });
    storage.addCopy(kind, 0);
  };

  const fadeRestoredServerIntoRunning = async (clock: AnimationClock) => {
    await fadeTo(clock, currentServer.status.element, 0, 0.4);
    currentServer.setState('running');
  };

  return {
    viewBox: `0 0 ${WIDTH} ${HEIGHT}`,
    drawStart: draw,
    drawStill: () => {
      draw();
      setOpacity(currentServer.group, 0);
      setOpacity(spareServer.group, 1);
      spareServer.setState('restored');
      moveTo(key.group, spareServer.databasus.keySpot);
      setOpacity(key.group, 1);
      setOpacity(key.label, 0);
    },
    playPass: async (clock, onStage) => {
      onStage(0);
      await playStage(clock, STAGE_BUDGET_SECONDS[0], [
        fadeRestoredServerIntoRunning(clock),
        sendCopy(clock, 'database'),
        clock.wait(1.8).then(() => sendCopy(clock, 'databasus')),
      ]);

      onStage(1);
      currentServer.setState('lost');
      await playStage(clock, STAGE_BUDGET_SECONDS[1], [
        fadeTo(clock, currentServer.databasus.group, 0.35, 0.8),
      ]);

      onStage(2);
      await playStage(clock, STAGE_BUDGET_SECONDS[2], [
        (async () => {
          await fadeTo(clock, currentServer.group, 0, 0.4);
          await fadeIn(clock, spareServer.group, 0.6);
        })(),
      ]);

      onStage(3);
      await playStage(clock, STAGE_BUDGET_SECONDS[3], [
        (async () => {
          await bringKey(clock, key, keyStart, spareServer.databasus.keySpot);
          await flyBackup(clock, flights, {
            kind: 'databasus',
            from: storage.getNewestCopy('databasus', 0),
            to: DATABASUS.center,
            size: STORAGE.slotSize,
          });
          spareServer.setState('restored');
          await fadeTo(clock, key.group, 0, 0.4);
        })(),
      ]);

      onStage(4);
      await playStage(clock, STAGE_BUDGET_SECONDS[4], [
        sendCopy(clock, 'database'),
        clock.wait(0.8).then(() => sendCopy(clock, 'databasus')),
      ]);

      currentServer.setState('new');
      [currentServer, spareServer] = [spareServer, currentServer];
    },
  };
};
