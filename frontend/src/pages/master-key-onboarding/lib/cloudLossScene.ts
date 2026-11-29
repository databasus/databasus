import type { AnimationClock } from '@/pages/master-key-onboarding/lib/animationClock';
import {
  CLOUD_PANEL_LAYOUTS,
  type CloudView,
  drawCloudPanel,
  getDatabaseTop,
  getServerBottom,
  getServerTop,
  offset,
} from '@/pages/master-key-onboarding/lib/cloudPanel';
import {
  type CreateRecoveryScene,
  playStage,
} from '@/pages/master-key-onboarding/lib/recoveryScene';
import {
  type BackupKind,
  type KeyView,
  type Point,
  bringKey,
  clearScene,
  createSvgElement,
  drawCross,
  drawKey,
  fadeIn,
  fadeTo,
  flyBackup,
  moveTo,
  paint,
  setOpacity,
} from '@/pages/master-key-onboarding/lib/sceneCanvas';

const STAGE_BUDGET_SECONDS = [4.2, 4.4, 3.6, 4.0, 4.0];

const RETURN_SECONDS = 0.6;

export interface CloudRoles {
  lostCloud: number;
  rescueCloud: number;
}

// The clouds take turns, as on the website: the cloud restored in one pass is the one lost in the
// next.
export const getCloudRoles = (passIndex: number): CloudRoles => {
  const lostCloud = passIndex % 2;

  return { lostCloud, rescueCloud: 1 - lostCloud };
};

// The scene is drawn once and every pass continues from where the previous one ended: the storages
// keep their copies, and the lost cloud comes back empty while the next backups start.
export const createCloudLossScene: CreateRecoveryScene = (svg, labels, layoutName) => {
  const layout = CLOUD_PANEL_LAYOUTS[layoutName];
  const { panel } = layout;

  let flights: SVGGElement;
  let clouds: CloudView[] = [];
  let crosses: SVGGElement[] = [];
  let key: KeyView;
  let passIndex = 0;

  const showEmpty = ({ server, database }: CloudView) => {
    for (const part of [server.group, database.group, server.body, database.body]) {
      setOpacity(part, 0);
    }
    server.setTone('border');
    server.setNote('', 'muted');
    database.setNote('', 'muted');
  };

  const showRunning = ({ server, database }: CloudView) => {
    for (const part of [server.group, database.group, server.body, database.body]) {
      setOpacity(part, 1);
    }
    server.setTone('border');
    server.setNote('', 'muted');
    database.setNote(labels.databaseRunning, 'success');
  };

  const draw = () => {
    clearScene(svg);
    const scene = createSvgElement(svg, 'g');
    clouds = [
      drawCloudPanel(scene, layout, 0, labels.clouds[0], labels),
      drawCloudPanel(scene, layout, 1, labels.clouds[1], labels),
    ];
    crosses = clouds.map((cloud) => {
      const cross = drawCross(
        cloud.frame.parentElement!,
        { x: 0, y: 0, width: panel.width, height: panel.height },
        layout.storage.box.x,
      );
      setOpacity(cross, 0);

      return cross;
    });

    showRunning(clouds[0]);
    showEmpty(clouds[1]);

    key = drawKey(scene, { x: 0, y: 0 }, labels.masterKey, layout.keyLabelSize);
    setOpacity(key.group, 0);

    flights = createSvgElement(svg, 'g');
  };

  const returnLostCloud = async (clock: AnimationClock, cloudIndex: number) => {
    const cloud = clouds[cloudIndex];
    await Promise.all([
      fadeTo(clock, cloud.status.element, 0, RETURN_SECONDS),
      fadeTo(clock, crosses[cloudIndex], 0, RETURN_SECONDS),
      fadeTo(clock, cloud.server.group, 0, RETURN_SECONDS),
      fadeTo(clock, cloud.database.group, 0, RETURN_SECONDS),
    ]);
    await fadeTo(clock, cloud.content, 1, RETURN_SECONDS);
    paint(cloud.frame, 'surface', 'border');
    cloud.status.setText('');
    setOpacity(cloud.status.element, 1);
    showEmpty(cloud);
  };

  const sendCopies = async (clock: AnimationClock, home: CloudView, kind: BackupKind) => {
    if (kind === 'database') {
      await flyBackup(clock, flights, {
        kind,
        from: offset(home.origin, getDatabaseTop(layout)),
        to: offset(home.origin, getServerBottom(layout)),
        size: layout.storage.slotSize,
        durationSeconds: 0.5,
      });
    }

    const from = offset(home.origin, getServerTop(layout));
    await Promise.all(
      clouds.map((cloud, order) =>
        flyBackup(clock, flights, {
          kind,
          from,
          to: offset(cloud.origin, cloud.storage.reserveSlot(clock, kind, 0)),
          size: layout.storage.slotSize,
          delaySeconds: order * 0.1,
        }).then(() => cloud.storage.addCopy(kind, 0)),
      ),
    );
  };

  const loseCloud = (cloudIndex: number) => {
    const cloud = clouds[cloudIndex];
    paint(cloud.frame, 'surface', 'danger');
    cloud.status.setText(labels.cloudLost);
    setOpacity(crosses[cloudIndex], 1);
  };

  const showRestoredServer = ({ server }: CloudView) => {
    setOpacity(server.body, 1);
    server.setTone('success');
    server.setNote(labels.serverRestored, 'success');
  };

  const showRestoredDatabase = ({ database }: CloudView) => {
    setOpacity(database.body, 1);
    database.setNote(labels.databaseRestored, 'success');
  };

  const restoreFrom = (clock: AnimationClock, rescue: CloudView, kind: BackupKind, target: Point) =>
    flyBackup(clock, flights, {
      kind,
      from: offset(rescue.origin, rescue.storage.getNewestCopy(kind, 0)),
      to: offset(rescue.origin, target),
      size: layout.storage.slotSize,
    });

  return {
    viewBox: layout.viewBox,
    drawStart: draw,
    drawStill: () => {
      draw();
      const [home, rescue] = clouds;
      loseCloud(0);
      setOpacity(home.content, 0.35);
      setOpacity(rescue.server.group, 1);
      showRestoredServer(rescue);
      setOpacity(rescue.database.group, 1);
      showRestoredDatabase(rescue);
      moveTo(key.group, offset(rescue.origin, rescue.server.keySpot));
      setOpacity(key.group, 1);
      setOpacity(key.label, 0);
    },
    playPass: async (clock, onStage) => {
      const { lostCloud, rescueCloud } = getCloudRoles(passIndex);
      const home = clouds[lostCloud];
      const rescue = clouds[rescueCloud];

      onStage(0);
      showRunning(home);
      await playStage(clock, STAGE_BUDGET_SECONDS[0], [
        returnLostCloud(clock, rescueCloud),
        clock.wait(RETURN_SECONDS).then(() => sendCopies(clock, home, 'database')),
        clock.wait(RETURN_SECONDS + 1).then(() => sendCopies(clock, home, 'databasus')),
      ]);

      onStage(1);
      loseCloud(lostCloud);
      await playStage(clock, STAGE_BUDGET_SECONDS[1], [fadeTo(clock, home.content, 0.35, 0.8)]);

      onStage(2);
      rescue.server.setNote(labels.newServer, 'muted');
      await playStage(clock, STAGE_BUDGET_SECONDS[2], [fadeIn(clock, rescue.server.group, 0.8)]);

      onStage(3);
      // The key starts where the database will appear, which is still empty at this stage.
      const keyStart = offset(rescue.origin, layout.database.center);
      await playStage(clock, STAGE_BUDGET_SECONDS[3], [
        (async () => {
          await bringKey(clock, key, keyStart, offset(rescue.origin, rescue.server.keySpot));
          await restoreFrom(clock, rescue, 'databasus', layout.server.center);
          showRestoredServer(rescue);
          await fadeTo(clock, key.group, 0, 0.4);
        })(),
      ]);

      onStage(4);
      setOpacity(rescue.database.body, 0);
      setOpacity(rescue.database.group, 1);
      await playStage(clock, STAGE_BUDGET_SECONDS[4], [
        (async () => {
          await restoreFrom(clock, rescue, 'database', getServerTop(layout));
          await flyBackup(clock, flights, {
            kind: 'database',
            from: offset(rescue.origin, getServerBottom(layout)),
            to: offset(rescue.origin, getDatabaseTop(layout)),
            size: layout.storage.slotSize,
            durationSeconds: 0.5,
          });
          await fadeIn(clock, rescue.database.body, 0.4);
          showRestoredDatabase(rescue);
        })(),
      ]);

      passIndex += 1;
    },
  };
};
