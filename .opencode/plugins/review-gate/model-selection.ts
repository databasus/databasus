import type { ModelRef, ReviewProfile, SdkAgentInfo, SdkModelInfo } from "./types.ts";

const QUICK_VARIANT_ORDER = ["low", "minimal"] as const;
const FULL_VARIANT_ORDER = ["medium", "high"] as const;

export function parseModelSpec(spec: string): ModelRef | null {
  const trimmed = spec.trim();
  if (!trimmed) {
    return null;
  }

  const slashIndex = trimmed.indexOf("/");
  if (slashIndex <= 0 || slashIndex === trimmed.length - 1) {
    return null;
  }

  const providerID = trimmed.slice(0, slashIndex);
  const rest = trimmed.slice(slashIndex + 1);
  const hashIndex = rest.indexOf("#");

  if (hashIndex === -1) {
    return { providerID, id: rest };
  }

  const id = rest.slice(0, hashIndex);
  const variant = rest.slice(hashIndex + 1);
  if (!id) {
    return null;
  }

  return variant ? { providerID, id, variant } : { providerID, id };
}

export function getAvailableVariants(model: Pick<SdkModelInfo, "variants"> | undefined): string[] {
  if (!model) {
    return [];
  }

  return model.variants.map((variant) => variant.id);
}

export function selectVariant(
  availableVariants: readonly string[],
  tier: "quick" | "full",
  fallbackVariant?: string,
): string | undefined {
  const preferred = tier === "quick" ? QUICK_VARIANT_ORDER : FULL_VARIANT_ORDER;

  for (const candidate of preferred) {
    if (availableVariants.includes(candidate)) {
      return candidate;
    }
  }

  if (fallbackVariant && availableVariants.includes(fallbackVariant)) {
    return fallbackVariant;
  }

  return undefined;
}

function parseRequiredModelSpec(spec: string, source: string): ModelRef {
  const parsed = parseModelSpec(spec);
  if (!parsed) {
    throw new Error(
      `Invalid ${source} value "${spec}". Expected <provider/model> or <provider/model#variant>.`,
    );
  }

  return parsed;
}

export function resolveReviewModel(options: {
  explicitSpec?: string;
  envSpec?: string;
  reviewerAgent?: Pick<SdkAgentInfo, "id" | "model">;
  sessionModel?: ModelRef;
  defaultModel?: ModelRef | null;
  catalog: readonly Pick<SdkModelInfo, "providerID" | "id" | "variants" | "limit">[];
}): { inputLimit: number; quickModel: ModelRef; fullModel: ModelRef; profile: ReviewProfile } {
  const explicit = options.explicitSpec?.trim();
  const env = options.envSpec?.trim();

  const override =
    (explicit ? parseRequiredModelSpec(explicit, "--model") : undefined) ??
    (env ? parseRequiredModelSpec(env, "DATABASUS_REVIEW_MODEL") : undefined) ??
    options.reviewerAgent?.model;

  const baseModel = override ?? options.sessionModel ?? options.defaultModel ?? undefined;
  if (!baseModel) {
    throw new Error("No model is available for review. Configure a model in OpenCode.");
  }

  const catalogEntry = options.catalog.find(
    (item) => item.providerID === baseModel.providerID && item.id === baseModel.id,
  );
  const availableVariants = getAvailableVariants(catalogEntry);

  const resolveTier = (tier: "quick" | "full"): string | undefined => {
    if (override?.variant) {
      return availableVariants.length === 0 || availableVariants.includes(override.variant)
        ? override.variant
        : selectVariant(availableVariants, tier);
    }

    return selectVariant(availableVariants, tier, baseModel.variant);
  };

  const quickVariant = resolveTier("quick");
  const fullVariant = resolveTier("full");

  const quickModel: ModelRef = quickVariant
    ? { providerID: baseModel.providerID, id: baseModel.id, variant: quickVariant }
    : { providerID: baseModel.providerID, id: baseModel.id };

  const fullModel: ModelRef = fullVariant
    ? { providerID: baseModel.providerID, id: baseModel.id, variant: fullVariant }
    : { providerID: baseModel.providerID, id: baseModel.id };

  return {
    inputLimit: Math.min(
      catalogEntry?.limit.context ?? 64_000,
      catalogEntry?.limit.input ?? Infinity,
    ),
    quickModel,
    fullModel,
    profile: {
      providerID: baseModel.providerID,
      modelID: baseModel.id,
      quickVariant: quickVariant ?? "default",
      fullVariant: fullVariant ?? "default",
    },
  };
}
