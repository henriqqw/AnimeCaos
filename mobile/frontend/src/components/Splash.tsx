import { useEffect, useState } from "react";

const MIN_MS = 1_600;
const MAX_MS = 7_000;
const FADE_MS = 260;

/** The opening of the desktop, stacked for a phone. It leaves when the user's data is in. */
export function Splash({ progress, failed }: { progress: number; failed: boolean }) {
  const [waited, setWaited] = useState(false);
  const [expired, setExpired] = useState(false);
  const [gone, setGone] = useState(false);
  const [still, setStill] = useState(false);
  const leaving = failed || expired || (waited && progress >= 1);

  useEffect(() => {
    const timers = [window.setTimeout(() => setWaited(true), MIN_MS), window.setTimeout(() => setExpired(true), MAX_MS)];
    return () => timers.forEach(window.clearTimeout);
  }, []);

  useEffect(() => {
    if (!leaving) return;
    const timer = window.setTimeout(() => setGone(true), FADE_MS);
    return () => window.clearTimeout(timer);
  }, [leaving]);

  if (gone) return null;
  const percent = Math.round(Math.min(1, progress) * 100);
  return (
    <div className={`splash ${leaving ? "leaving" : ""}`} role="status" aria-label="Abrindo o AnimeCaos">
      {still ? (
        <img className="splash-mascot" src="./mascots/poses/animecaos-pose-startup-v2.webp" alt="" />
      ) : (
        <video className="splash-mascot" src="./avatar_loop.webm" autoPlay muted loop playsInline onError={() => setStill(true)} />
      )}
      <img className="splash-wordmark" src="./animecaos-wordmark.webp" alt="AnimeCaos" />
      <span className="splash-divider" />
      <div className="splash-progress">
        <span><span style={{ width: `${percent}%` }} /></span>
        <strong>{percent}%</strong>
      </div>
    </div>
  );
}
