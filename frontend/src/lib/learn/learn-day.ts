// Both client and server assume a Japan-resident learner. JST has no daylight saving, so no tzdata lookup is needed.
const LEARN_DAY_OFFSET_MS = 9 * 60 * 60 * 1000;

// Day-scoped client state must expire at the server's `StartOfLearnDay` boundary.
export function learnDayKey(now: Date = new Date()): string {
  return new Date(now.getTime() + LEARN_DAY_OFFSET_MS).toISOString().slice(0, 10);
}
