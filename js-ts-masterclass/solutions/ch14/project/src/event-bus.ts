export type EventMap = Record<string, unknown>;

export class EventBus<Events extends EventMap> {
  private readonly listeners = new Map<
    keyof Events,
    Set<(payload: never) => void>
  >();

  on<Key extends keyof Events>(
    event: Key,
    listener: (payload: Events[Key]) => void,
  ): () => void {
    let eventListeners = this.listeners.get(event);
    if (!eventListeners) {
      eventListeners = new Set();
      this.listeners.set(event, eventListeners);
    }
    const erasedListener = listener as (payload: never) => void;
    eventListeners.add(erasedListener);
    return () => eventListeners?.delete(erasedListener);
  }

  emit<Key extends keyof Events>(event: Key, payload: Events[Key]): void {
    const eventListeners = this.listeners.get(event);
    if (!eventListeners) return;
    for (const listener of eventListeners) listener(payload as never);
  }
}
