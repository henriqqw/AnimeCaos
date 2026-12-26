import { useEffect, useRef, useState } from "react";

const TURN_MS = 7_000;

export type SpotlightItem = { key: string; title: string; meta: string; image?: string; description?: string; onSelect: () => void };

/** The rotating highlight at the top of the home and manga tabs, as on the desktop. */
export function Spotlight({ eyebrow, action, items, active }: { eyebrow: string; action: string; items: SpotlightItem[]; active: boolean }) {
  const [index, setIndex] = useState(0);
  const touch = useRef(0);
  const count = items.length;
  const item = items[index % Math.max(1, count)];

  useEffect(() => {
    if (!active || count < 2) return;
    const timer = window.setTimeout(() => setIndex((value) => (value + 1) % count), TURN_MS);
    return () => window.clearTimeout(timer);
  }, [active, count, index]);

  if (!item) return null;
  const move = (step: number) => setIndex((value) => (value + step + count) % count);
  return (
    <section
      className="spotlight"
      aria-label={`Destaque: ${item.title}`}
      onTouchStart={(event) => { touch.current = event.touches[0].clientX; }}
      onTouchEnd={(event) => {
        const distance = event.changedTouches[0].clientX - touch.current;
        if (Math.abs(distance) > 50) move(distance < 0 ? 1 : -1);
      }}
    >
      {item.image ? <img key={item.key} src={item.image} alt="" referrerPolicy="no-referrer" onError={(event) => { event.currentTarget.hidden = true; }} /> : null}
      <div className="spotlight-body">
        <p className="eyebrow">{eyebrow}</p>
        <h1>{item.title}</h1>
        {item.meta ? <p className="spotlight-meta">{item.meta}</p> : null}
        {item.description ? <p className="spotlight-text">{item.description}</p> : null}
        <button type="button" className="primary-button" onClick={item.onSelect}>{action}</button>
      </div>
      {count > 1 ? (
        <div className="dots">
          {items.map((other, position) => (
            <button key={other.key} type="button" aria-label={`Destaque ${position + 1} de ${count}`} aria-current={position === index} onClick={() => setIndex(position)} />
          ))}
        </div>
      ) : null}
    </section>
  );
}
