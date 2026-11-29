// The service the views call: the generated Wails bindings, or an in-memory
// fake when built with VITE_MOCK=1 (npm run dev:mock) for interface work.
// The fake is loaded with a dynamic import, so it never enters the
// production bundle.
import { Events } from "@wailsio/runtime";
import * as real from "../bindings/github.com/Publicthrone547/SAT_Formulix/appservice.js";

export type * from "../bindings/github.com/Publicthrone547/SAT_Formulix/internal/core/models.js";

export type { Task } from "../bindings/github.com/Publicthrone547/SAT_Formulix/internal/tasks/models.js";

export type Api = typeof real;

export const useMock = import.meta.env.VITE_MOCK === "1";

type Bus = { on(name: string, cb: (d: unknown) => void): () => void };
let impl: Api = real;
let bus: Bus | null = null;

/** Loads the fake service in mock builds; a no-op otherwise. */
export async function initApi(): Promise<void> {
  if (!useMock) return;
  const mock = await import("./mock");
  impl = mock.service as unknown as Api;
  bus = mock.bus;
}

/** The service. Every call goes through here so the mock can stand in. */
export const api: Api = new Proxy({} as Api, {
  get: (_t, name: string) => (impl as Record<string, unknown>)[name],
});

/** Subscribe to a Go event; returns the unsubscribe function. */
export function on<T = unknown>(name: string, cb: (data: T) => void): () => void {
  if (bus) return bus.on(name, cb as (d: unknown) => void);
  return Events.On(name, (ev: { data: unknown }) => cb(ev.data as T));
}

export function errMsg(e: unknown): string {
  if (e instanceof Error) return e.message;
  if (typeof e === "string") return e;
  const m = (e as { message?: string } | null)?.message;
  return m ?? String(e);
}
