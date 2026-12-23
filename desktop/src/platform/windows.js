import fs from "node:fs";
import { createRequire } from "node:module";
import { dirname, join, parse, resolve } from "node:path";

const koffi = createRequire(import.meta.url)("koffi");
const kernel = koffi.load("kernel32.dll");
const security = koffi.load("advapi32.dll");
const close = kernel.func("int CloseHandle(intptr_t)");
const getLastError = kernel.func("uint32_t GetLastError()");
const free = kernel.func("void *LocalFree(void *)");
const attributes = kernel.func("uint32_t GetFileAttributesW(str16)");
const shortPath = kernel.func("uint32_t GetShortPathNameW(str16, void *, uint32_t)");
const getDriveType = kernel.func("int GetDriveTypeW(str16)");
const create = kernel.func("int CreateDirectoryW(str16, void *)");
const getSecurity = security.func("int GetFileSecurityW(str16, int, void *, int, void *)");
const describe = security.func(
  "int ConvertSecurityDescriptorToStringSecurityDescriptorW(void *, int, int, _Out_ void **, void *)",
);
const convert = security.func(
  "int ConvertStringSecurityDescriptorToSecurityDescriptorW(str16, int, _Out_ void **, void *)",
);
const openToken = security.func("int OpenProcessToken(intptr_t, int, _Out_ intptr_t *)");
const getToken = security.func("int GetTokenInformation(intptr_t, int, void *, int, void *)");
const sidString = security.func("int ConvertSidToStringSidW(void *, _Out_ void **)");

function requireAccess(success) {
  if (!success) throw new Error("Cannot verify Desktop access");
}

function readString(pointer) {
  try {
    return koffi.decode(pointer, "char16_t", -1);
  } finally {
    free(pointer);
  }
}

function getAccount(handle) {
  const token = [null];
  requireAccess(openToken(handle, 8, token));

  try {
    const user = Buffer.alloc(256);
    requireAccess(getToken(token[0], 1, user, user.length, Buffer.alloc(4)));

    const text = [null];
    requireAccess(sidString(koffi.decode(user, "void *"), text));
    return readString(text[0]);
  } finally {
    close(token[0]);
  }
}

const account = getAccount(-1);

export function getProfileDirectory(override) {
  const root = override ?? process.env.LOCALAPPDATA;
  if (!root || !/^[a-z]:[\\/]/i.test(root) || getDriveType(parse(root).root) !== 3) {
    throw new Error("Invalid Desktop profile location");
  }

  return override === undefined ? resolve(root, "Databasus") : resolve(root);
}

export function getInitdbOptions(bin) {
  // initdb embeds the system-encoded path to sql_features.txt in UTF-8 SQL.
  const share = join(bin, "../share");
  if (/^[\p{ASCII}]+$/u.test(share)) return [];

  const buffer = Buffer.alloc(65536);
  const length = shortPath(share, buffer, buffer.length / 2);
  requireAccess(length && length < buffer.length / 2);

  return ["-L", buffer.toString("utf16le", 0, length * 2)];
}

function checkPath(path) {
  requireAccess(!(attributes(path) & 0x400));
}

function privateAccess(flags) {
  return "O:" + account + "D:P(A;" + flags + ";FA;;;" + account + ")";
}

function checkAccess(path, isDirectory) {
  checkPath(path);
  const buffer = Buffer.alloc(65536);
  requireAccess(getSecurity(path, 5, buffer, buffer.length, Buffer.alloc(4)));

  const text = [null];
  requireAccess(describe(buffer, 1, 5, text, null));

  const descriptor = readString(text[0]).replace(/D:(AI|P)?\(A;(OICI)?(ID)?;/, "D:P(A;$2;");
  requireAccess(descriptor === privateAccess(isDirectory ? "OICI" : ""));
}

export function prepareDirectory(path) {
  if (!fs.lstatSync(path, { throwIfNoEntry: false })) {
    const descriptor = [null];
    requireAccess(convert(privateAccess("OICI"), 1, descriptor, null));

    try {
      const flags = Buffer.alloc(24);
      flags.writeUInt32LE(flags.length);
      flags.writeBigUInt64LE(koffi.address(descriptor[0]), 8);
      create(path, flags);
    } finally {
      free(descriptor[0]);
    }
  }

  requireAccess(fs.lstatSync(path).isDirectory());
  checkAccess(path, true);
}

export function prepareProfileRoot(root) {
  requireAccess(root !== parse(root).root);
  let parent = parse(root).root;
  checkPath(parent);
  for (const part of dirname(root).slice(parent.length).split("\\")) {
    parent = join(parent, part);
    checkPath(parent);
  }

  prepareDirectory(root);
  return root;
}

export function hasSafeFile(path) {
  const entry = fs.lstatSync(path, { throwIfNoEntry: false });
  if (!entry) return false;

  requireAccess(entry.isFile() && entry.nlink === 1);
  checkAccess(path, false);
  return true;
}

const lockPath = (root) => join(root, "desktop.lock");

export function lockProfile(root) {
  const path = lockPath(root);
  hasSafeFile(path);

  try {
    // libuv's UV_FS_O_EXLOCK denies sharing until the last inherited handle closes.
    return fs.openSync(path, fs.constants.O_CREAT | fs.constants.O_RDWR | 0x10000000);
  } catch (error) {
    if (error.code !== "EBUSY") throw error;
  }
}

export function isLockedRoot(root, lock) {
  return (
    fs.statSync(lockPath(root), { bigint: true }).ino === fs.fstatSync(lock, { bigint: true }).ino
  );
}

const snapshot = kernel.func("intptr_t CreateToolhelp32Snapshot(int, int)");
const first = kernel.func("int Process32FirstW(intptr_t, void *)");
const next = kernel.func("int Process32NextW(intptr_t, void *)");
const openProcess = kernel.func("intptr_t OpenProcess(int, int, int)");
const image = kernel.func("int QueryFullProcessImageNameW(intptr_t, int, void *, void *)");
const query = koffi
  .load("ntdll.dll")
  .func("int NtQueryInformationProcess(intptr_t, int, void *, int, void *)");
const readMemory = kernel.func(
  "int ReadProcessMemory(intptr_t, uintptr_t, void *, size_t, void *)",
);
const connections = koffi
  .load("iphlpapi.dll")
  .func("int GetExtendedTcpTable(void *, void *, int, int, int, int)");

function getWorkingDirectory(handle) {
  function read(address, size) {
    requireAccess(size > 0 && address !== 0n);
    const bytes = Buffer.alloc(size);
    requireAccess(readMemory(handle, address, bytes, size, null));
    return bytes;
  }

  // On Windows x64 the PEB points to process parameters whose CurrentDirectory starts at byte 56.
  const info = Buffer.alloc(48);
  requireAccess(query(handle, 0, info, info.length, null) === 0);
  const parameters = read(info.readBigUInt64LE(8) + 32n, 8).readBigUInt64LE();
  const directory = read(parameters + 56n, 16);

  return read(directory.readBigUInt64LE(8), directory.readUInt16LE()).toString("utf16le");
}

function ownsListener(pid, port) {
  const size = new Uint32Array(1);
  requireAccess(connections(null, size, 0, 2, 3, 0) === 122);
  const table = Buffer.alloc(size[0]);
  requireAccess(connections(table, size, 0, 2, 3, 0) === 0);

  for (let offset = 4; offset < 4 + table.readUInt32LE() * 24; offset += 24) {
    if (
      table.readUInt32LE(offset + 20) === pid &&
      table.readUInt32BE(offset + 4) === 0x7f000001 &&
      table.readUInt16BE(offset + 8) === port
    )
      return true;
  }

  return false;
}

function getPostgresProcesses(pid) {
  const processes = snapshot(2, 0);
  const candidates = [];
  const entry = Buffer.alloc(568);
  entry.writeUInt32LE(entry.length);

  try {
    requireAccess(first(processes, entry));
    do {
      const current = entry.readUInt32LE(8);
      const name = entry.toString("utf16le", 44).split("\0")[0].toLowerCase();
      if (current === pid) {
        requireAccess(name === "postgres.exe");
        return [pid];
      }

      if (name === "postgres.exe") candidates.push(current);
    } while (next(processes, entry));

    return candidates;
  } finally {
    close(processes);
  }
}

function isSameFile(left, right) {
  const source = fs.statSync(left, { bigint: true });
  const target = fs.statSync(right, { bigint: true });
  return source.dev === target.dev && source.ino === target.ino;
}

export function getServerPid({ pid, bin, port, path }) {
  for (const candidate of getPostgresProcesses(pid)) {
    const handle = openProcess(0x410, 0, candidate);
    if (!handle) {
      if (candidate !== pid) {
        const error = getLastError();
        if (error === 5 || error === 87) continue;
      }

      requireAccess(handle);
    }

    try {
      if (candidate !== pid && getAccount(handle) !== account) continue;

      const isClusterDirectory = isSameFile(getWorkingDirectory(handle), path);
      if (candidate !== pid) {
        requireAccess(!isClusterDirectory);
        continue;
      }

      requireAccess(isClusterDirectory && getAccount(handle) === account);

      const executable = Buffer.alloc(65536);
      const length = new Uint32Array([32768]);
      requireAccess(image(handle, 0, executable, length));
      requireAccess(
        isSameFile(executable.toString("utf16le", 0, length[0] * 2), join(bin, "postgres.exe")),
      );
      requireAccess(ownsListener(pid, port));

      return pid;
    } finally {
      close(handle);
    }
  }
}

// PostgreSQL's Windows runtime writes the data directory in the system code page.
const decode = kernel.func("int MultiByteToWideChar(int, int, void *, int, void *, int)");
export function readText(file) {
  const contents = fs.readFileSync(file);
  const bytes = Buffer.alloc(contents.length * 2);
  const length = decode(0, 8, contents, contents.length, bytes, contents.length);
  requireAccess(length);

  return bytes.toString("utf16le", 0, length * 2);
}
