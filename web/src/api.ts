import createClient from "openapi-fetch";
import { z } from "zod";
import type { components, paths } from "./schema";

type Schemas = components["schemas"];
export type BoardState = Schemas["Board"];
export type Session = Schemas["Session"];
export type Action = Pick<Schemas["Move"], "action" | "uci">;
export const api = createClient<paths>({
  baseUrl: location.origin,
  fetch: (req) =>
    fetch(req, {
      signal: AbortSignal.any([req.signal, AbortSignal.timeout(12000)]),
    }),
});

const summary = z.object({
  id: z.string(),
  revision: z.number().int().nonnegative(),
  result: z.enum(["*", "1-0", "0-1", "1/2-1/2"]),
});
export const games = z.array(summary);
export const board = summary.extend({
  fen: z.string(),
  turn: z.enum(["w", "b"]),
  reason: z.string(),
  canClaim: z.boolean(),
  legal: z.array(z.string()),
  history: z.array(z.object({ uci: z.string(), san: z.string() })),
}) satisfies z.ZodType<BoardState>;
export const session = z.object({
  exam: z.string().optional(),
  onlineImports: z.boolean().optional(),
  chessComSync: z.boolean().optional(),
  username: z.string(),
  csrf: z.string(),
  revision: z.number().int(),
  goal: z.string(),
  experience: z.enum(["beginner", "intermediate", "advanced"]),
  minutes: z.number(),
  timezone: z.string(),
  language: z.string(),
  aiSharing: z.boolean(),
}) satisfies z.ZodType<Session>;
export class RequestError extends Error {
  constructor(public status: number) {
    super(String(status));
  }
}
export function read<T>(
  result: { data?: unknown; response: Response },
  schema: z.ZodType<T>,
): T {
  if (!result.response.ok) throw new RequestError(result.response.status);
  return schema.parse(result.data);
}
export const empty = z.object({});
export function message(e: unknown) {
  if (e instanceof RequestError) {
    switch (e.status) {
      case 400:
        return "Check your entries and try again.";
      case 401:
        return "Check your username and password.";
      case 403:
        return "Access denied. Refresh and sign in again.";
      case 404:
        return "This game is unavailable.";
      case 409:
        return "The saved position changed. Review it before trying again.";
      case 422:
        return "Illegal move. Choose a legal destination.";
      case 429:
        return "Too many attempts. Try again shortly.";
    }
  }
  return "Could not reach the server. Check your connection and retry.";
}
export const header = (user: Session) => ({ "X-CSRF-Token": user.csrf });
export const command = (revision = 0) => ({
  commandId: crypto.randomUUID(),
  revision,
});
