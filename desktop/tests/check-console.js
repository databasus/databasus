import assert from "node:assert/strict";
import koffi from "koffi";

// Inspect the server's console in a separate process to preserve the test runner's console.
const kernel = koffi.load("kernel32.dll");
const detach = kernel.func("int FreeConsole()");
const attach = kernel.func("int AttachConsole(uint32_t)");
const getLastError = kernel.func("uint32_t GetLastError()");
const getWindow = kernel.func("intptr_t GetConsoleWindow()");
const isVisible = koffi.load("user32.dll").func("int IsWindowVisible(intptr_t)");

detach();
if (attach(Number(process.argv[2]))) {
  assert.equal(isVisible(getWindow()), 0, "PostgreSQL has a visible console window");
} else {
  // ERROR_INVALID_HANDLE means the server has no console.
  assert.equal(getLastError(), 6, "Cannot inspect PostgreSQL console");
}
