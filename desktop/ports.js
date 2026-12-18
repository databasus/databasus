import { createServer } from "node:net";

function isAvailable(port) {
  return new Promise((resolve, reject) => {
    const probe = createServer();
    probe.once("error", (error) => {
      if (error.code === "EADDRINUSE" || error.code === "EACCES") resolve(false);
      else reject(error);
    });
    probe.listen(port, "127.0.0.1", () => probe.close(() => resolve(true)));
  });
}

export async function selectPorts(saved, postgresPort) {
  const ports = postgresPort ? { postgresPort } : {};
  const services = postgresPort ? ["backendPort"] : ["backendPort", "postgresPort"];

  for (const service of services) {
    if (saved && (await isAvailable(saved[service]))) ports[service] = saved[service];
  }

  let port = 47300;
  for (const service of services) {
    if (ports[service]) continue;

    while (port <= 47499 && (Object.values(ports).includes(port) || !(await isAvailable(port)))) {
      port++;
    }

    if (port > 47499) throw new Error("Too few free Desktop ports on 127.0.0.1");

    ports[service] = port++;
  }

  return ports;
}
