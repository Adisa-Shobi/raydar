"use client";

import { useEffect, useRef } from "react";

/**
 * Tracks scroll progress (0 → 1) through a section: 0 when its top edge
 * reaches the fold, 1 when its bottom edge leaves it. Passive scroll+resize
 * listener sets a target; a damped follower eases --p toward it each frame
 * so motion coasts to a stop instead of freezing the instant scroll does.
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
    let target = 0;
    let current = 0;

    function computeTarget() {
      const rect = el!.getBoundingClientRect();
      const vh = window.innerHeight;
      const total = rect.height + vh;
      return Math.min(1, Math.max(0, (vh - rect.top) / total));
    }

    function tick() {
      current += (target - current) * 0.12;
      if (Math.abs(target - current) > 0.0005) {
        el!.style.setProperty("--p", current.toFixed(4));
        raf = requestAnimationFrame(tick);
      } else {
        current = target;
        el!.style.setProperty("--p", current.toFixed(4));
        raf = 0;
      }
    }

    function onScroll() {
      target = computeTarget();
      if (!raf) raf = requestAnimationFrame(tick);
    }

    target = current = computeTarget();
    el.style.setProperty("--p", current.toFixed(4));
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
