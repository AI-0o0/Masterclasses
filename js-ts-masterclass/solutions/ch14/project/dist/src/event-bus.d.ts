export type EventMap = Record<string, unknown>;
export declare class EventBus<Events extends EventMap> {
    private readonly listeners;
    on<Key extends keyof Events>(event: Key, listener: (payload: Events[Key]) => void): () => void;
    emit<Key extends keyof Events>(event: Key, payload: Events[Key]): void;
}
