export function createEmitter() {
  const listenersByEvent = new Map();

  function on(eventName, listener) {
    if (typeof listener !== "function")
      throw new TypeError("Listener must be a function");
    const listeners = listenersByEvent.get(eventName) ?? [];
    listeners.push(listener);
    listenersByEvent.set(eventName, listeners);
    return () => off(eventName, listener);
  }

  function off(eventName, listener) {
    const listeners = listenersByEvent.get(eventName);
    if (!listeners) return false;
    const index = listeners.indexOf(listener);
    if (index < 0) return false;
    listeners.splice(index, 1);
    if (listeners.length === 0) listenersByEvent.delete(eventName);
    return true;
  }

  function emit(eventName, payload) {
    const listeners = [...(listenersByEvent.get(eventName) ?? [])];
    for (const listener of listeners) listener(payload);
    return listeners.length;
  }

  return Object.freeze({ on, off, emit });
}
