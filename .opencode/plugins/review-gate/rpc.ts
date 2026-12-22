import { Rpc } from "@opencode/plugin/rpc";

export const ReviewGateRpc = Rpc.define({
  id: "review-gate",
  methods: {
    doctor: {
      input: {
        type: "object",
        additionalProperties: false,
      },
      output: {
        type: "object",
        properties: {
          ok: { type: "boolean" },
          pluginID: { type: "string" },
          directory: { type: "string" },
          stateDir: { type: "string" },
          stateWritable: { type: "boolean" },
          maxContextTokens: { type: "number" },
          modelsTotal: { type: "number" },
          modelsOverLimit: { type: "number" },
          reviewerAgentPresent: { type: "boolean" },
          submitReviewToolPresent: { type: "boolean" },
          reviewDiffToolPresent: { type: "boolean" },
          idleHookRegistered: { type: "boolean" },
          pythonPath: { type: "string" },
          openspecPath: { type: "string" },
          missingAssets: {
            type: "array",
            items: { type: "string" },
          },
        },
        required: [
          "ok",
          "pluginID",
          "directory",
          "stateDir",
          "stateWritable",
          "maxContextTokens",
          "modelsTotal",
          "modelsOverLimit",
          "reviewerAgentPresent",
          "submitReviewToolPresent",
          "reviewDiffToolPresent",
          "idleHookRegistered",
          "pythonPath",
          "openspecPath",
          "missingAssets",
        ],
        additionalProperties: false,
      },
    },
    review: {
      input: {
        type: "object",
        properties: {
          change: { type: "string" },
          model: { type: "string" },
        },
        additionalProperties: false,
      },
      output: {
        type: "object",
        properties: {
          exitCode: { type: "number" },
          report: { type: "string" },
          model: { type: "string" },
        },
        required: ["exitCode", "report", "model"],
        additionalProperties: false,
      },
    },
    "change-budget": {
      input: {
        type: "object",
        properties: {
          change: { type: "string", minLength: 1 },
        },
        required: ["change"],
        additionalProperties: false,
      },
      output: {
        type: "object",
        properties: {
          accepted: { type: "boolean" },
          report: { type: "string" },
        },
        required: ["accepted", "report"],
        additionalProperties: false,
      },
    },
  },
  events: {},
});
