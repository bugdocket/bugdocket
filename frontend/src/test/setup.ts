import '@testing-library/jest-dom/vitest'

HTMLElement.prototype.hasPointerCapture ??= () => false
Element.prototype.scrollIntoView = () => {}
HTMLElement.prototype.setPointerCapture ??= () => {}
HTMLElement.prototype.releasePointerCapture ??= () => {}

class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}

globalThis.ResizeObserver ??= ResizeObserverStub as unknown as typeof ResizeObserver
