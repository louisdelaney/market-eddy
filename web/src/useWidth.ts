import { useLayoutEffect, useRef, useState } from "react";

/** Measures an element, so a chart can be drawn at its real size and text never stretches. */
export function useWidth() {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    setWidth(ref.current!.clientWidth); // straight away, so that nothing flashes
    const observer = new ResizeObserver(([entry]) => setWidth(Math.floor(entry!.contentRect.width)));
    observer.observe(ref.current!);
    return () => observer.disconnect();
  }, []);
  return [ref, width] as const;
}
