import { useEffect, useRef, useState } from "react";
import { api } from "./api";

// api.Image returns the whole image as a base64 data URL over the Wails
// bridge. Keep the most recent ones, so returning to a screen or the Home
// spotlight cycling through its banners does not fetch them again, and share
// a request in flight between the card and the spotlight that show one image.
// Failures and empty answers are not kept.
const cachedImageLimit = 96;
const cachedImages = new Map<string, string>();
const pendingImages = new Map<string, Promise<string>>();

function cachedImage(src: string): string {
  const value = cachedImages.get(src);
  if (value === undefined) return "";
  cachedImages.delete(src);
  cachedImages.set(src, value);
  return value;
}

function loadImage(src: string): Promise<string> {
  const cached = cachedImage(src);
  if (cached) return Promise.resolve(cached);
  let pending = pendingImages.get(src);
  if (!pending) {
    pending = api
      .Image(src)
      .then((value) => {
        if (value) {
          cachedImages.set(src, value);
          if (cachedImages.size > cachedImageLimit) cachedImages.delete(cachedImages.keys().next().value!);
        }
        return value;
      })
      .finally(() => pendingImages.delete(src));
    pendingImages.set(src, pending);
  }
  return pending;
}

export default function Image({
  src,
  alt = "",
  onError,
  onLoadFailure,
  ...props
}: React.ImgHTMLAttributes<HTMLImageElement> & { onLoadFailure?: () => void }) {
  const [value, setValue] = useState(() => (typeof src === "string" ? cachedImage(src) : "")),
    [visible, setVisible] = useState(false);
  const ref = useRef<HTMLImageElement>(null);
  const failureHandler = useRef(onLoadFailure);
  useEffect(() => { failureHandler.current = onLoadFailure; }, [onLoadFailure]);
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setVisible(true);
          observer.disconnect();
        }
      },
      { rootMargin: "200px" },
    );
    if (ref.current) observer.observe(ref.current);
    return () => observer.disconnect();
  }, []);
  useEffect(() => {
    let active = true;
    if (visible && typeof src === "string")
      loadImage(src)
        .then((v) => {
          if (active) setValue(v);
        })
        .catch(() => {
          if (active) {
            setValue("");
            failureHandler.current?.();
          }
        });
    return () => {
      active = false;
    };
  }, [src, visible]);
  return <img {...props} ref={ref} src={value || undefined} alt={alt} onError={(event) => { onError?.(event); onLoadFailure?.(); }} />;
}
