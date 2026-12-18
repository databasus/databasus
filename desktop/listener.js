import { once } from "node:events";
import { createServer } from "node:net";

export async function listen(port, accepted = []) {
  const listener = createServer((socket) => {
    accepted.push(socket.remotePort);
    socket.end();
  });
  listener.listen(port, "127.0.0.1");
  await once(listener, "listening");

  return listener;
}
