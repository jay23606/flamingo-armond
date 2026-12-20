import type { MutationCatchOutcome } from "@/lib/apollo/errors";

/** Field-level validation error surfaced inline under a form control. */
export type ValidationError = { field: string; message: string };

/** The server rejected one input field. */
export type ValidationFailure = { status: "validation" } & ValidationError;

/** The mutation resolved with a payload this client does not know. */
export type UnexpectedPayload = { status: "unexpected" };

/**
 * Result of a mutation hook. `Extra` lists the outcomes this mutation can
 * also return, so a switch never has to handle an impossible case.
 * @public
 */
export type MutationOutcome<
  Success extends object = object,
  Extra extends { status: string } = never,
> = ({ status: "success" } & Success) | MutationCatchOutcome | Extra;
