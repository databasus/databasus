import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import fs from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { withBackend } from "../src/backend.js";
import { profileRoot, resources, sql, withPostgres } from "./backend-cluster.js";
import { startLocalS3 } from "./local-s3.mjs";
import * as workspace from "./workspace.mjs";

function createApiClient(baseUrl) {
  let sessionCookie = "";

  return async function request(path, body, method = body ? "POST" : "GET") {
    const headers = { "Content-Type": "application/json" };
    if (sessionCookie) headers.Cookie = sessionCookie;

    const response = await fetch(`${baseUrl}/api/v1/${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });

    const setCookie = response.headers.get("set-cookie");
    if (setCookie) sessionCookie = setCookie.split(";")[0];

    const text = await response.text();
    const parsed = text ? JSON.parse(text) : null;
    if (!response.ok) {
      const error = new Error(`${path} returned ${response.status}`);
      error.status = response.status;
      error.body = parsed;
      throw error;
    }

    return parsed;
  };
}

function listFiles(dir, output = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = join(dir, entry.name);
    if (entry.isDirectory()) listFiles(fullPath, output);
    else if (entry.isFile()) output.push(fullPath);
  }
  return output;
}

test("backs up and restores encrypted PostgreSQL data through local-s3 against the real backend", async (context) => {
  using home = fs.mkdtempDisposableSync(join(tmpdir(), "desktop-local-s3-"));
  const s3Root = join(home.path, "s3");
  const accessKey = "local-s3-" + randomUUID().slice(0, 8);
  const secretKey = "secret-" + randomUUID();
  const s3 = await startLocalS3({ rootDir: s3Root, accessKey, bucket: "backups" });

  try {
    const appRoot = profileRoot(join(home.path, "app"));
    const sourceRoot = profileRoot(join(home.path, "orders"));

    await withPostgres(
      async ({ candidate: sourceCandidate }) => {
        const connection = workspace.seedOrders({
          root: sourceRoot,
          candidate: sourceCandidate,
          sql,
        });

        await withPostgres(
          async (session) => {
            const { candidate } = session;
            await withBackend(
              session,
              async () => {
                const baseUrl = `http://127.0.0.1:${candidate.backendPort}`;
                const request = createApiClient(baseUrl);

                await request("users", workspace.account);
                const workspaceId = await workspace.finishSetup(request);

                const rejected = await request("storage-tests", {
                  workspaceId,
                  settings: {
                    type: "S3",
                    s3Bucket: "backups",
                    s3Endpoint: s3.endpoint,
                    s3Region: "us-east-1",
                    s3AccessKey: "wrong-access-key",
                    s3SecretKey: secretKey,
                    isVirtualHostedStyle: false,
                    isSkipTlsVerify: false,
                  },
                });
                assert.equal(rejected.isConnected, false);

                const connected = await request("storage-tests", {
                  workspaceId,
                  settings: {
                    type: "S3",
                    s3Bucket: "backups",
                    s3Endpoint: s3.endpoint,
                    s3Region: "us-east-1",
                    s3AccessKey: accessKey,
                    s3SecretKey: secretKey,
                    isVirtualHostedStyle: false,
                    isSkipTlsVerify: false,
                  },
                });
                assert.equal(
                  connected.isConnected,
                  true,
                  connected.error || "S3 connection failed",
                );

                const { id: storageId } = await request("storages", {
                  workspaceId,
                  name: "Local S3",
                  settings: {
                    type: "S3",
                    s3Bucket: "backups",
                    s3Endpoint: s3.endpoint,
                    s3Region: "us-east-1",
                    s3AccessKey: accessKey,
                    s3SecretKey: secretKey,
                    isVirtualHostedStyle: false,
                    isSkipTlsVerify: false,
                  },
                });

                const orders = await workspace.createOrders(request, {
                  workspaceId,
                  connection,
                });
                const backup = await workspace.scheduleBackup({
                  request,
                  context,
                  storageId,
                  orders,
                });

                assert.deepEqual(backup.copies, [{ storageId, status: "STORED" }]);
                const storedFiles = listFiles(join(s3Root, "backups"));
                assert.ok(
                  storedFiles.some((filePath) => filePath.includes(backup.id)),
                  "encrypted backup object missing from local-s3 disk root",
                );

                await workspace.restoreOrders({
                  request,
                  context,
                  connection,
                  backupId: backup.id,
                  database: "restored",
                });

                const rows = "SELECT * FROM notes ORDER BY 1";
                assert.equal(sql(sourceRoot, rows, "restored"), sql(sourceRoot, rows, "orders"));
              },
              { resources },
            );
          },
          { root: appRoot, resources },
        );
      },
      { root: sourceRoot, resources },
    );
  } finally {
    await s3.close();
  }
});
