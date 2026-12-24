import { createHash, randomUUID } from "node:crypto";
import { mkdirSync, readFileSync, renameSync, rmSync, statSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { join } from "node:path";
import { buffer } from "node:stream/consumers";

const bucket = "backups";
const xmlNamespace = "http://s3.amazonaws.com/doc/2006-03-01/";

function reply(response, status, body = "") {
  response.writeHead(status, { "Content-Type": "application/xml" });
  response.end(body);
}

function etag(bytes) {
  return `"${createHash("md5").update(bytes).digest("hex")}"`;
}

function replyToBucketQuery(response, searchParams, objects) {
  if (searchParams.has("versioning")) {
    return reply(response, 200, `<VersioningConfiguration xmlns="${xmlNamespace}"/>`);
  }

  const prefix = searchParams.get("prefix") ?? "";
  if (!/^[\w./-]*$/.test(prefix)) return reply(response, 400);

  const filter = `<Prefix>${prefix}</Prefix><IsTruncated>false</IsTruncated>`;

  if (searchParams.has("uploads")) {
    return reply(
      response,
      200,
      `<ListMultipartUploadsResult xmlns="${xmlNamespace}">${filter}</ListMultipartUploadsResult>`,
    );
  }

  const entries = [...objects.keys()].filter((objectKey) => objectKey.startsWith(prefix));
  const contents = entries.map((objectKey) => {
    const stats = statSync(objects.get(objectKey));
    return `<Contents><Key>${objectKey}</Key><Size>${stats.size}</Size><LastModified>${stats.mtime.toISOString()}</LastModified></Contents>`;
  });

  return reply(
    response,
    200,
    `<ListBucketResult xmlns="${xmlNamespace}">${filter}${contents.join("")}</ListBucketResult>`,
  );
}

// Keep objects outside both Windows profiles. Only the small test uploads stay in memory.
export async function startLocalS3({ rootDir, accessKey }) {
  const directory = join(rootDir, bucket);
  mkdirSync(directory, { recursive: true });
  const uploads = new Map();
  const objects = new Map();

  const server = createServer(async (request, response) => {
    try {
      if (!request.headers.authorization?.includes(`Credential=${accessKey}/`)) {
        return reply(response, 403, "<Error><Code>AccessDenied</Code></Error>");
      }

      const { pathname, searchParams } = new URL(request.url, "http://127.0.0.1");
      const [, name, ...parts] = decodeURIComponent(pathname).split("/");
      if (name !== bucket) return reply(response, 404, "<Error><Code>NoSuchBucket</Code></Error>");

      const key = parts.join("/");

      if (!key && request.method === "GET") {
        return replyToBucketQuery(response, searchParams, objects);
      }

      // The fixture inserts keys into XML responses without escaping them.
      if (!/^[\w./-]+$/.test(key)) return reply(response, 400);

      const uploadId = searchParams.get("uploadId");

      if (request.method === "POST" && searchParams.has("uploads")) {
        const id = randomUUID();
        uploads.set(id, { key, parts: new Map() });

        return reply(
          response,
          200,
          `<InitiateMultipartUploadResult xmlns="${xmlNamespace}"><Bucket>${bucket}</Bucket><Key>${key}</Key><UploadId>${id}</UploadId></InitiateMultipartUploadResult>`,
        );
      }

      const upload = uploads.get(uploadId);
      if (uploadId && upload?.key !== key) return reply(response, 404);

      if (request.method === "DELETE") {
        if (upload) uploads.delete(uploadId);
        else if (objects.has(key)) {
          rmSync(objects.get(key));
          objects.delete(key);
        }

        return reply(response, 204);
      }

      if (request.method === "PUT") {
        const bytes = await buffer(request);

        if (upload) upload.parts.set(Number(searchParams.get("partNumber")), bytes);
        else store(key, bytes);

        response.setHeader("ETag", etag(bytes));
        return reply(response, 200);
      }

      if (request.method === "POST" && upload) {
        const ordered = [...upload.parts].sort(([a], [b]) => a - b);
        const bytes = Buffer.concat(ordered.map(([, part]) => part));

        store(key, bytes);
        uploads.delete(uploadId);

        return reply(
          response,
          200,
          `<CompleteMultipartUploadResult xmlns="${xmlNamespace}"><Bucket>${bucket}</Bucket><Key>${key}</Key><ETag>${etag(bytes)}</ETag></CompleteMultipartUploadResult>`,
        );
      }

      if (!objects.has(key)) return reply(response, 404, "<Error><Code>NoSuchKey</Code></Error>");

      if (!["HEAD", "GET"].includes(request.method)) return reply(response, 405);

      const path = objects.get(key);
      const bytes = readFileSync(path);

      response.writeHead(200, {
        "Content-Length": bytes.length,
        "Last-Modified": statSync(path).mtime.toUTCString(),
        ETag: etag(bytes),
      });
      response.end(bytes);
    } catch {
      reply(response, 500, "<Error><Code>InternalError</Code></Error>");
    }
  });

  function store(key, bytes) {
    const path = join(directory, "object-" + encodeURIComponent(key));
    writeFileSync(path, bytes);
    objects.set(key, path);
  }

  await new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });

  return {
    endpoint: `http://127.0.0.1:${server.address().port}`,
    close: () => new Promise((resolve) => server.close(resolve)),
  };
}

if (import.meta.main) {
  const [rootDir, accessKey, readyFile] = process.argv.slice(2);
  if (!rootDir || !accessKey || !readyFile) throw new Error("Missing S3 fixture arguments");

  const { endpoint } = await startLocalS3({ rootDir, accessKey });

  writeFileSync(readyFile + ".tmp", JSON.stringify({ endpoint }));
  renameSync(readyFile + ".tmp", readyFile);
}
