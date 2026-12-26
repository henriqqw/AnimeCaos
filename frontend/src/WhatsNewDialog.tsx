import { useEffect, useId, useRef, type ReactNode } from "react";
import { releaseNotesURL, releasesFor, releases as allReleases, type WhatsNewIcon, type WhatsNewRelease } from "./whatsNew";

const dateFormat = new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "long", year: "numeric" });
// Noon keeps the date the same in every time zone.
const releaseDate = (iso: string) => dateFormat.format(new Date(`${iso}T12:00:00`));

function ItemIcon({ name, renderIcon }: { name: WhatsNewIcon; renderIcon: (name: string) => ReactNode }) {
  return <span className="whats-new-icon" aria-hidden="true">{name === "discord" ? <img src="/discord.svg" alt="" /> : renderIcon(name)}</span>;
}

/**
 * "O que há de novo": shown once after an update and again from the version in
 * the sidebar or from Settings (docs/SYSTEM_DESIGN.md, the one dialog of the
 * app). It renders outside .app, like the startup splash, while .app is inert,
 * so focus stays here; it carries data-theme and the interface scale because
 * the theme tokens live on .app.
 */
export default function WhatsNewDialog({
  version,
  since = "",
  theme,
  scale,
  releases = allReleases,
  renderIcon,
  openLink,
  onClose,
  returnFocus,
}: {
  version: string;
  since?: string;
  theme: string;
  scale: number;
  releases?: WhatsNewRelease[];
  renderIcon: (name: string) => ReactNode;
  openLink: (url: string) => void;
  onClose: () => void;
  /** Called after the dialog leaves, when .app is no longer inert. */
  returnFocus?: () => void;
}) {
  const titleId = useId(), dateId = useId(), skippedId = useId();
  const continueRef = useRef<HTMLButtonElement>(null);
  const handlers = useRef({ onClose, returnFocus });
  handlers.current = { onClose, returnFocus };
  const { current, skipped } = releasesFor(version, since, releases);
  useEffect(() => {
    continueRef.current?.focus();
    // The app's shortcuts and the paged reader listen on window: while the
    // dialog is open, keys stop here, and Escape closes it.
    const onKey = (event: KeyboardEvent) => {
      event.stopPropagation();
      if (event.key === "Escape") {
        event.preventDefault();
        handlers.current.onClose();
      }
    };
    window.addEventListener("keydown", onKey, true);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      handlers.current.returnFocus?.();
    };
  }, []);
  if (!current) return null;
  return (
    <div className="whats-new" data-theme={theme} style={{ fontSize: `${scale}rem` }} onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
      <section className="whats-new-card" role="dialog" aria-modal="true" aria-labelledby={titleId} aria-describedby={dateId}>
        <header className="whats-new-header">
          <p className="whats-new-eyebrow">
            <span>Novidades</span>
            <span className="whats-new-version">v{version}</span>
          </p>
          {current.mascot && <img className="whats-new-mascot" src={current.mascot} alt="" aria-hidden="true" decoding="async" />}
          <h2 id={titleId}>{current.headline}</h2>
          <p id={dateId} className="whats-new-date">Versão de {releaseDate(current.date)}</p>
        </header>
        <div className="whats-new-body">
          <ul className="whats-new-items">
            {current.items.map((item) => (
              <li key={item.title}>
                <ItemIcon name={item.icon} renderIcon={renderIcon} />
                <span className="whats-new-item-text">
                  <strong>{item.title}</strong>
                  <span>{item.text}</span>
                </span>
              </li>
            ))}
          </ul>
          {!!current.fixes?.length && (
            <section className="whats-new-fixes" aria-label="Também nesta versão">
              <h3>Também nesta versão</h3>
              <ul>{current.fixes.map((fix) => <li key={fix}>{fix}</li>)}</ul>
            </section>
          )}
          {skipped.length > 0 && (
            <section className="whats-new-skipped" aria-labelledby={skippedId}>
              <h3 id={skippedId}>Também desde a v{since}</h3>
              {skipped.map((release) => (
                <details key={release.version}>
                  <summary>
                    <span className="whats-new-skipped-version">v{release.version}</span>
                    <span>{release.headline}</span>
                  </summary>
                  <ul>
                    {release.items.map((item) => (
                      <li key={item.title}><strong>{item.title}</strong> <span>{item.text}</span></li>
                    ))}
                  </ul>
                </details>
              ))}
            </section>
          )}
        </div>
        <footer className="whats-new-footer">
          <button type="button" className="whats-new-notes" onClick={() => openLink(releaseNotesURL(version))}>
            Notas completas {renderIcon("external")}
          </button>
          <button type="button" className="whats-new-continue" ref={continueRef} onClick={onClose}>Continuar</button>
        </footer>
      </section>
    </div>
  );
}
