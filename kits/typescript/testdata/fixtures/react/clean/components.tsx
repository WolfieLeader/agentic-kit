// The patterns the React layer's rules lead to, each of which must lint clean.
import { Component, useEffect, useEffectEvent, useState, useSyncExternalStore, type ErrorInfo, type ReactNode } from "react";

// A ref is a prop in React 19 (forwardRef is banned).
export function TextInput({ ref, label }: { ref?: React.Ref<HTMLInputElement>; label: string }) {
  return (
    <label>
      {label}
      <input ref={ref} type="text" />
    </label>
  );
}

// An Effect Event reads the newest props without a "latest ref" written during render (react/refs).
export function Ticker({ onTick }: { onTick: (now: number) => void }) {
  const tick = useEffectEvent(onTick);

  useEffect(() => {
    const id = setInterval(() => tick(Date.now()), 1000);
    return () => clearInterval(id);
  }, []);

  return null;
}

// An external store is read with useSyncExternalStore, not copied into state by an effect
// (react/set-state-in-effect).
function subscribe(onChange: () => void) {
  window.addEventListener("online", onChange);
  window.addEventListener("offline", onChange);
  return () => {
    window.removeEventListener("online", onChange);
    window.removeEventListener("offline", onChange);
  };
}

export function OnlineBadge() {
  const online = useSyncExternalStore(subscribe, () => navigator.onLine, () => true);
  return <span>{online ? "Online" : "Offline"}</span>;
}

// An impure value is read once, in a lazy initializer (react/purity).
export function Since() {
  const [start] = useState(() => Date.now());
  return <time dateTime={new Date(start).toISOString()}>{new Date(start).toLocaleTimeString()}</time>;
}

// React 19 writes an error boundary only as a class, which prefer-function-component allows.
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  override componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack);
  }

  override render() {
    return this.state.failed ? <p role="alert">Something went wrong.</p> : this.props.children;
  }
}

// A listbox on <ul> with options on <li>, the WAI-ARIA Authoring Practices pattern.
export function Picker({ items, selected, onSelect }: { items: string[]; selected: string; onSelect: (item: string) => void }) {
  return (
    <ul role="listbox" aria-label="Fruit" tabIndex={0}>
      {items.map((item) => (
        <li key={item} role="option" aria-selected={item === selected} onClick={() => onSelect(item)} onKeyDown={() => onSelect(item)}>
          {item}
        </li>
      ))}
    </ul>
  );
}

// A label whose text sits three elements deep still names its control.
export function Search() {
  return (
    <form action="/search">
      <label>
        <div>
          <span>Search</span>
        </div>
        <input name="q" type="search" />
      </label>
      <button type="submit">Go</button>
    </form>
  );
}

// A scrolling code block takes focus so keyboard users can scroll it, and role="list" restores
// list semantics that VoiceOver drops when CSS removes the bullets.
export function Snippets({ snippets }: { snippets: string[] }) {
  return (
    <ul role="list">
      {snippets.map((code) => (
        <li key={code}>
          <pre tabIndex={0}>{code}</pre>
        </li>
      ))}
    </ul>
  );
}

// target="_blank" implies noopener in every current browser.
export function External({ href }: { href: string }) {
  return (
    <a href={href} target="_blank">
      Docs
    </a>
  );
}
