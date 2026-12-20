// A fixed seed makes failures reproducible and keeps Stryker verdicts stable.
import fc from "fast-check";

const raw = process.env.FC_SEED?.trim();
const seed = raw ? Number(raw) : 20260928;
if (!Number.isSafeInteger(seed)) {
  throw new Error(`FC_SEED must be an integer, got ${JSON.stringify(raw)}`);
}
fc.configureGlobal({ numRuns: 100, seed });
