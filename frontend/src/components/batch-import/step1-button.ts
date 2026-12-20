import type { ValidationResult } from "./validate-result";

type Step1ButtonState = {
  hasText: boolean;
  validating: boolean;
  result: ValidationResult | null;
  isStale: boolean;
};

type Step1ButtonAction = "validate" | "continue";

type Step1ButtonSpec =
  | { action: null; labelKey: "validate" | "validating"; disabled: true }
  | { action: Step1ButtonAction; labelKey: "validate" | "import"; disabled: false };

// A string action discriminant keeps the state machine independently unit-testable.
export function resolveStep1Button(state: Step1ButtonState): Step1ButtonSpec {
  if (!state.hasText) {
    return { labelKey: "validate", action: null, disabled: true };
  }
  if (state.validating) {
    return { labelKey: "validating", action: null, disabled: true };
  }
  if (state.result?.valid === true && !state.isStale) {
    return { labelKey: "import", action: "continue", disabled: false };
  }
  return { labelKey: "validate", action: "validate", disabled: false };
}
