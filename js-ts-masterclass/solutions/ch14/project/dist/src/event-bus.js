export class EventBus {
    listeners = new Map();
    on(event, listener) {
        let eventListeners = this.listeners.get(event);
        if (!eventListeners) {
            eventListeners = new Set();
            this.listeners.set(event, eventListeners);
        }
        const erasedListener = listener;
        eventListeners.add(erasedListener);
        return () => eventListeners?.delete(erasedListener);
    }
    emit(event, payload) {
        const eventListeners = this.listeners.get(event);
        if (!eventListeners)
            return;
        for (const listener of eventListeners)
            listener(payload);
    }
}
//# sourceMappingURL=event-bus.js.map