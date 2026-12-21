import type { MutationCatchOutcome } from "@/lib/apollo/errors";

export type ValidationError = { field: string; message: string };

export type ValidationFailure = { status: "validation" } & ValidationError;

export type UnexpectedPayload = { status: "unexpected" };

/** @public */
export type MutationOutcome<
  Success extends object = object,
  Extra extends { status: string } = never,
> = ({ status: "success" } & Success) | MutationCatchOutcome | Extra;
