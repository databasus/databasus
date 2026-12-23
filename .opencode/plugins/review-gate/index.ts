import { Plugin } from "@opencode/plugin";
import { PLUGIN_ID, setupReviewGate } from "./plugin.ts";
import { ReviewGateRpc } from "./rpc.ts";

export default Plugin.define({
  id: PLUGIN_ID,
  async setup(ctx) {
    return setupReviewGate(ctx, ReviewGateRpc);
  },
});
