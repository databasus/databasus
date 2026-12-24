import { createHash, randomUUID } from "node:crypto";
import { mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { dirname, join, relative, resolve, sep } from "node:path";
import { pathToFileURL } from "node:url";

const XML_NS = "http://s3.amazonaws.com/doc/2006-03-01/";

function escapeXml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&apos;");
}

function sendXml(response, statusCode, body) {
  const payload = Buffer.from('<?xml version="1.0" encoding="UTF-8"?>' + body, "utf8");
  response.writeHead(statusCode, {
    "Content-Type": "application/xml",
    "Content-Length": payload.length,
  });
  response.end(payload);
}

function sendError(response, statusCode, code, message) {
  sendXml(
    response,
    statusCode,
    `<Error><Code>${escapeXml(code)}</Code><Message>${escapeXml(message)}</Message></Error>`,
  );
}

function decodeAwsChunked(buffer) {
  const chunks = [];
  let offset = 0;

  while (offset < buffer.length) {
    const lineEnd = buffer.indexOf("\r\n", offset);
    if (lineEnd === -1) break;

    const header = buffer.subarray(offset, lineEnd).toString("ascii");
    const sizeHex = header.split(";")[0].trim();
    const size = Number.parseInt(sizeHex, 16);
    if (Number.isNaN(size)) break;

    offset = lineEnd + 2;
    if (size === 0) break;

    chunks.push(buffer.subarray(offset, offset + size));
    offset += size + 2;
  }

  return Buffer.concat(chunks);
}

async function readRequestBody(request) {
  const chunks = [];
  for await (const chunk of request) chunks.push(chunk);
  const raw = Buffer.concat(chunks);

  const encoding = String(request.headers["content-encoding"] || "").toLowerCase();
  const payloadHash = String(request.headers["x-amz-content-sha256"] || "");
  if (encoding.includes("aws-chunked") || payloadHash.startsWith("STREAMING-")) {
    return decodeAwsChunked(raw);
  }

  return raw;
}

function md5Hex(buffer) {
  return createHash("md5").update(buffer).digest("hex");
}

function resolveInside(baseDir, key) {
  const normalizedBase = resolve(baseDir);
  const candidate = resolve(normalizedBase, ...key.split("/"));
  if (candidate !== normalizedBase && !candidate.startsWith(normalizedBase + sep)) {
    return null;
  }

  return candidate;
}

function walkFiles(baseDir, currentDir = baseDir, output = []) {
  let entries;
  try {
    entries = readdirSync(currentDir, { withFileTypes: true });
  } catch {
    return output;
  }

  for (const entry of entries) {
    const fullPath = join(currentDir, entry.name);
    if (entry.isDirectory()) {
      walkFiles(baseDir, fullPath, output);
    } else if (entry.isFile()) {
      const key = relative(baseDir, fullPath).split(sep).join("/");
      const stats = statSync(fullPath);
      output.push({ key, fullPath, stats });
    }
  }

  return output;
}

function isAuthorized(request, accessKey) {
  const auth = String(request.headers.authorization || "");
  if (auth.includes(`Credential=${accessKey}/`)) return true;

  const url = new URL(request.url, "http://127.0.0.1");
  const credential = url.searchParams.get("X-Amz-Credential") || "";
  return credential.startsWith(`${accessKey}/`);
}

export async function startLocalS3({
  rootDir,
  accessKey,
  bucket = "backups",
  host = "127.0.0.1",
  port = 0,
}) {
  const storageRoot = resolve(rootDir);
  const uploadsRoot = join(storageRoot, ".multipart");
  mkdirSync(join(storageRoot, bucket), { recursive: true });
  mkdirSync(uploadsRoot, { recursive: true });

  const uploads = new Map();

  const server = createServer(async (request, response) => {
    try {
      if (!isAuthorized(request, accessKey)) {
        sendError(response, 403, "AccessDenied", "Access Denied");
        return;
      }

      const url = new URL(request.url, "http://127.0.0.1");
      const trimmedPath = url.pathname.replace(/^\/+/, "");
      const slashIndex = trimmedPath.indexOf("/");
      const bucketName = decodeURIComponent(
        slashIndex === -1 ? trimmedPath : trimmedPath.slice(0, slashIndex),
      );
      const objectKey =
        slashIndex === -1 ? "" : decodeURIComponent(trimmedPath.slice(slashIndex + 1));

      if (!bucketName || bucketName.includes("..") || bucketName.startsWith(".")) {
        sendError(response, 400, "InvalidBucketName", "Invalid bucket name");
        return;
      }

      const bucketDir = resolveInside(storageRoot, bucketName);
      if (!bucketDir) {
        sendError(response, 400, "InvalidBucketName", "Invalid bucket name");
        return;
      }

      if (!objectKey) {
        await handleBucketRequest({ request, response, url, bucketName, bucketDir });
        return;
      }

      const objectPath = resolveInside(bucketDir, objectKey);
      if (!objectPath) {
        sendError(response, 400, "InvalidArgument", "Invalid object key");
        return;
      }

      await handleObjectRequest({
        request,
        response,
        url,
        bucketName,
        objectKey,
        objectPath,
        uploads,
        uploadsRoot,
      });
    } catch (error) {
      sendError(response, 500, "InternalError", error?.message || "Internal error");
    }
  });

  await new Promise((resolveListen, rejectListen) => {
    server.once("error", rejectListen);
    server.listen(port, host, resolveListen);
  });

  const address = server.address();
  const endpoint = `http://${host}:${address.port}`;

  return {
    server,
    port: address.port,
    endpoint,
    close: () => new Promise((resolveClose) => server.close(resolveClose)),
  };
}

async function handleBucketRequest({ request, response, url, bucketName, bucketDir }) {
  const exists = () => {
    try {
      return statSync(bucketDir).isDirectory();
    } catch {
      return false;
    }
  };

  if (request.method === "PUT") {
    mkdirSync(bucketDir, { recursive: true });
    response.writeHead(200);
    response.end();
    return;
  }

  if (!exists()) {
    sendError(response, 404, "NoSuchBucket", "The specified bucket does not exist");
    return;
  }

  if (request.method === "HEAD") {
    response.writeHead(200);
    response.end();
    return;
  }

  if (request.method === "POST" && url.searchParams.has("delete")) {
    const body = (await readRequestBody(request)).toString("utf8");
    const keys = [...body.matchAll(/<Key>([^<]+)<\/Key>/g)].map((match) => match[1]);
    const deletedXml = keys
      .map((key) => {
        const target = resolveInside(bucketDir, key);
        if (target) rmSync(target, { force: true });
        return `<Deleted><Key>${escapeXml(key)}</Key></Deleted>`;
      })
      .join("");
    sendXml(response, 200, `<DeleteResult xmlns="${XML_NS}">${deletedXml}</DeleteResult>`);
    return;
  }

  if (request.method === "GET") {
    if (url.searchParams.has("location")) {
      sendXml(
        response,
        200,
        `<LocationConstraint xmlns="${XML_NS}">us-east-1</LocationConstraint>`,
      );
      return;
    }

    if (url.searchParams.has("versioning")) {
      sendXml(response, 200, `<VersioningConfiguration xmlns="${XML_NS}"/>`);
      return;
    }

    if (url.searchParams.has("object-lock")) {
      sendError(
        response,
        404,
        "ObjectLockConfigurationNotFoundError",
        "Object Lock configuration does not exist for this bucket",
      );
      return;
    }

    if (url.searchParams.has("uploads")) {
      sendXml(
        response,
        200,
        `<ListMultipartUploadsResult xmlns="${XML_NS}"><Bucket>${escapeXml(bucketName)}</Bucket><IsTruncated>false</IsTruncated></ListMultipartUploadsResult>`,
      );
      return;
    }

    const prefix = url.searchParams.get("prefix") || "";
    const files = walkFiles(bucketDir)
      .filter((item) => item.key.startsWith(prefix))
      .sort((a, b) => a.key.localeCompare(b.key));

    if (url.searchParams.has("versions")) {
      const versionsXml = files
        .map(
          (item) =>
            `<Version><Key>${escapeXml(item.key)}</Key><VersionId>null</VersionId><IsLatest>true</IsLatest><LastModified>${item.stats.mtime.toISOString()}</LastModified><ETag>"${md5Hex(readFileSync(item.fullPath))}"</ETag><Size>${item.stats.size}</Size></Version>`,
        )
        .join("");
      sendXml(
        response,
        200,
        `<ListVersionsResult xmlns="${XML_NS}"><Name>${escapeXml(bucketName)}</Name><Prefix>${escapeXml(prefix)}</Prefix><IsTruncated>false</IsTruncated>${versionsXml}</ListVersionsResult>`,
      );
      return;
    }

    const contentsXml = files
      .map(
        (item) =>
          `<Contents><Key>${escapeXml(item.key)}</Key><LastModified>${item.stats.mtime.toISOString()}</LastModified><ETag>"${md5Hex(readFileSync(item.fullPath))}"</ETag><Size>${item.stats.size}</Size><StorageClass>STANDARD</StorageClass></Contents>`,
      )
      .join("");
    sendXml(
      response,
      200,
      `<ListBucketResult xmlns="${XML_NS}"><Name>${escapeXml(bucketName)}</Name><Prefix>${escapeXml(prefix)}</Prefix><KeyCount>${files.length}</KeyCount><MaxKeys>1000</MaxKeys><IsTruncated>false</IsTruncated>${contentsXml}</ListBucketResult>`,
    );
    return;
  }

  sendError(response, 405, "MethodNotAllowed", "Method not allowed");
}

async function handleObjectRequest({
  request,
  response,
  url,
  bucketName,
  objectKey,
  objectPath,
  uploads,
  uploadsRoot,
}) {
  const uploadId = url.searchParams.get("uploadId");

  if (request.method === "POST" && url.searchParams.has("uploads")) {
    const id = randomUUID();
    const uploadDir = join(uploadsRoot, id);
    mkdirSync(uploadDir, { recursive: true });
    uploads.set(id, { bucketName, objectKey, objectPath, uploadDir, parts: new Map() });
    sendXml(
      response,
      200,
      `<InitiateMultipartUploadResult xmlns="${XML_NS}"><Bucket>${escapeXml(bucketName)}</Bucket><Key>${escapeXml(objectKey)}</Key><UploadId>${id}</UploadId></InitiateMultipartUploadResult>`,
    );
    return;
  }

  if (request.method === "PUT" && uploadId) {
    const upload = uploads.get(uploadId);
    if (!upload) {
      sendError(response, 404, "NoSuchUpload", "The specified upload does not exist");
      return;
    }

    const partNumber = Number.parseInt(url.searchParams.get("partNumber") || "", 10);
    const body = await readRequestBody(request);
    const partPath = join(upload.uploadDir, String(partNumber));
    writeFileSync(partPath, body);
    const etag = `"${md5Hex(body)}"`;
    upload.parts.set(partNumber, partPath);
    response.writeHead(200, { ETag: etag });
    response.end();
    return;
  }

  if (request.method === "POST" && uploadId) {
    const upload = uploads.get(uploadId);
    if (!upload) {
      sendError(response, 404, "NoSuchUpload", "The specified upload does not exist");
      return;
    }

    await readRequestBody(request);
    const orderedParts = [...upload.parts.entries()].sort((a, b) => a[0] - b[0]);
    const combined = Buffer.concat(orderedParts.map(([, partPath]) => readFileSync(partPath)));
    mkdirSync(dirname(upload.objectPath), { recursive: true });
    writeFileSync(upload.objectPath, combined);
    rmSync(upload.uploadDir, { recursive: true, force: true });
    uploads.delete(uploadId);

    const etag = `"${md5Hex(combined)}"`;
    sendXml(
      response,
      200,
      `<CompleteMultipartUploadResult xmlns="${XML_NS}"><Bucket>${escapeXml(bucketName)}</Bucket><Key>${escapeXml(objectKey)}</Key><ETag>${etag}</ETag></CompleteMultipartUploadResult>`,
    );
    return;
  }

  if (request.method === "DELETE" && uploadId) {
    const upload = uploads.get(uploadId);
    if (upload) {
      rmSync(upload.uploadDir, { recursive: true, force: true });
      uploads.delete(uploadId);
    }
    response.writeHead(204);
    response.end();
    return;
  }

  if (request.method === "PUT") {
    const body = await readRequestBody(request);
    mkdirSync(dirname(objectPath), { recursive: true });
    writeFileSync(objectPath, body);
    response.writeHead(200, { ETag: `"${md5Hex(body)}"` });
    response.end();
    return;
  }

  if (request.method === "DELETE") {
    rmSync(objectPath, { force: true });
    response.writeHead(204);
    response.end();
    return;
  }

  let stats;
  try {
    stats = statSync(objectPath);
    if (!stats.isFile()) throw new Error("not a file");
  } catch {
    sendError(response, 404, "NoSuchKey", "The specified key does not exist");
    return;
  }

  const contents = readFileSync(objectPath);
  const headers = {
    "Content-Type": "application/octet-stream",
    "Content-Length": contents.length,
    ETag: `"${md5Hex(contents)}"`,
    "Last-Modified": stats.mtime.toUTCString(),
    "Accept-Ranges": "bytes",
  };

  if (request.method === "HEAD") {
    response.writeHead(200, headers);
    response.end();
    return;
  }

  if (request.method === "GET") {
    const range = request.headers.range;
    if (range) {
      const match = /^bytes=(\d+)-(\d*)$/.exec(range);
      if (match) {
        const start = Number.parseInt(match[1], 10);
        const end = match[2]
          ? Math.min(Number.parseInt(match[2], 10), contents.length - 1)
          : contents.length - 1;
        const slice = contents.subarray(start, end + 1);
        response.writeHead(206, {
          ...headers,
          "Content-Length": slice.length,
          "Content-Range": `bytes ${start}-${end}/${contents.length}`,
        });
        response.end(slice);
        return;
      }
    }

    response.writeHead(200, headers);
    response.end(contents);
    return;
  }

  sendError(response, 405, "MethodNotAllowed", "Method not allowed");
}

const isCliEntry =
  process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href;
if (isCliEntry) {
  const [rootDir, accessKey, bucket = "backups", readyFile] = process.argv.slice(2);
  if (!rootDir || !accessKey) {
    console.error("Usage: node local-s3.mjs <rootDir> <accessKey> [bucket] [readyFile]");
    process.exit(2);
  }

  const started = await startLocalS3({ rootDir, accessKey, bucket });
  const metadata = JSON.stringify({ port: started.port, endpoint: started.endpoint });
  if (readyFile) {
    writeFileSync(readyFile, metadata, "utf8");
  } else {
    console.log(metadata);
  }

  const shutdown = async () => {
    await started.close();
    process.exit(0);
  };
  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);
}
