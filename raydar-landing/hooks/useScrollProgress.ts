"use client";

import { useEffect, useRef } from "react";

/**
 * Tracks scroll progress (0 → 1) through a section: 0 when its top edge
 * reaches the fold, 1 when its bottom edge leaves it. Passive scroll+resize
 * listener, coalesced into one rAF, writes the value as --p on the ref'd
 * element so pure CSS can read it.
 */
export function useScrollProgress<T extends HTMLElement>() {
  const ref = useRef<T>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    // Reduced motion: leave whatever --p the stylesheet defaults to (final
    // state) rather than tracking scroll.
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    let raf = 0;

    function update() {
      raf = 0;
      const rect = el!.getBoundingClientRect();
      const vh = window.innerHeight;
      const total = rect.height + vh;
      const p = Math.min(1, Math.max(0, (vh - rect.top) / total));
      el!.style.setProperty("--p", p.toFixed(4));
    }

    function onScroll() {
      if (raf) return;
      raf = requestAnimationFrame(update);
    }

    update();
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll, { passive: true });
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      cancelAnimationFrame(raf);
    };
  }, []);

  return ref;
}
