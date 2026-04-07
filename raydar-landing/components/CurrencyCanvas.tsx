"use client";

import { useEffect, useRef } from "react";

const CURRENCIES = [
  "$", "€", "£", "¥", "₦", "KSh", "RWF", "₹", "₩",
  "GH₵", "CHF", "د.إ", "R", "A$", "C$", "฿", "kr",
  "USh", "TZS", "XOF", "MAD", "EGP", "ZAR", "BRL", "MXN",
];

const BASE_SIZE    = 11;
const MAX_SIZE     = 38;
const INFLUENCE    = 160;
const INFLUENCE_SQ = INFLUENCE * INFLUENCE; // avoids sqrt for most dots
const MIN_DIST     = 80;
const MIN_DIST_SQ  = MIN_DIST * MIN_DIST;
const CURSOR_FORCE = 0.07;
const FRICTION     = 0.93;
const GYRO_FORCE   = 0.04;

interface Dot {
  x: number;
  y: number;
  vx: number;
  vy: number;
  currency: string;
  baseW: number;
}

export default function CurrencyCanvas() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const mouse     = useRef({ x: -9999, y: -9999 });
  const prevMouse = useRef({ x: -9999, y: -9999 });
  const dots      = useRef<Dot[]>([]);
  const raf       = useRef(0);

  useEffect(() => {
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

    // Cast to non-nullable — TypeScript doesn't narrow through closure boundaries,
    // so we assert once here; the runtime guards below still protect against null.
    const canvas = canvasRef.current as HTMLCanvasElement;
    const ctx    = canvas?.getContext("2d") as CanvasRenderingContext2D;
    if (!canvas || !ctx) return;

    // CSS-pixel canvas dimensions — updated in resize(), used in draw()
    let cssW = 0;
    let cssH = 0;
    let running = true;

    // ── Dot placement (Bridson Poisson disk) ───────────────────────────
    function buildDots() {
      const w = cssW, h = cssH;
      const cellSize = MIN_DIST / Math.SQRT2;
      const gridW = Math.ceil(w / cellSize);
      const gridH = Math.ceil(h / cellSize);
      const grid: (Dot | null)[] = new Array(gridW * gridH).fill(null);

      function cellIdx(x: number, y: number) {
        return Math.floor(y / cellSize) * gridW + Math.floor(x / cellSize);
      }

      function valid(x: number, y: number): boolean {
        if (x < 0 || x >= w || y < 0 || y >= h) return false;
        const col = Math.floor(x / cellSize);
        const row = Math.floor(y / cellSize);
        for (let dr = -2; dr <= 2; dr++) {
          for (let dc = -2; dc <= 2; dc++) {
            const nc = col + dc, nr = row + dr;
            if (nc < 0 || nc >= gridW || nr < 0 || nr >= gridH) continue;
            const n = grid[nr * gridW + nc];
            if (n) {
              const ddx = x - n.x, ddy = y - n.y;
              if (ddx * ddx + ddy * ddy < MIN_DIST_SQ) return false; // no sqrt
            }
          }
        }
        return true;
      }

      ctx.font = `400 ${BASE_SIZE}px Inter, sans-serif`;
      dots.current = [];
      const active: { x: number; y: number }[] = [];
      let idx = 0;

      function place(x: number, y: number) {
        const currency = CURRENCIES[idx++ % CURRENCIES.length];
        const baseW    = ctx.measureText(currency).width;
        const d: Dot   = { x, y, vx: 0, vy: 0, currency, baseW };
        dots.current.push(d);
        grid[cellIdx(x, y)] = d;
        active.push({ x, y });
      }

      place(Math.random() * w, Math.random() * h);

      while (active.length > 0) {
        const i = Math.floor(Math.random() * active.length);
        const p = active[i];
        let found = false;
        for (let k = 0; k < 30; k++) {
          const angle = Math.random() * Math.PI * 2;
          const r     = MIN_DIST * (1 + Math.random());
          const nx    = p.x + r * Math.cos(angle);
          const ny    = p.y + r * Math.sin(angle);
          if (valid(nx, ny)) { place(nx, ny); found = true; break; }
        }
        // swap-and-pop: O(1) removal vs splice O(n)
        if (!found) { active[i] = active[active.length - 1]; active.pop(); }
      }
    }

    let resizeTimer = 0;

    function resize() {
      const parent = canvas.parentElement;
      if (!parent) return;
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      cssW = parent.offsetWidth;
      cssH = parent.offsetHeight;
      canvas.width  = cssW * dpr;
      canvas.height = cssH * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0); // idempotent on re-resize
      invalidateRect(); // canvas position may have changed
      buildDots();
    }

    function debouncedResize() {
      clearTimeout(resizeTimer);
      resizeTimer = window.setTimeout(resize, 100);
    }

    // ── Main draw loop ──────────────────────────────────────────────────
    function draw() {
      if (!running) return;

      ctx.clearRect(0, 0, cssW, cssH);
      const m  = mouse.current;
      const pm = prevMouse.current;

      // ── Physics pass ───────────────────────────────────────────────────
      const validDelta = m.x !== -9999 && pm.x !== -9999;
      const dmx = validDelta ? m.x - pm.x : 0;
      const dmy = validDelta ? m.y - pm.y : 0;
      const margin = 60;

      for (const d of dots.current) {
        d.vx = (d.vx - dmx * CURSOR_FORCE) * FRICTION;
        d.vy = (d.vy - dmy * CURSOR_FORCE) * FRICTION;
        d.x += d.vx;
        d.y += d.vy;
        if (d.x < -margin)         d.x += cssW + margin * 2;
        if (d.x > cssW + margin)   d.x -= cssW + margin * 2;
        if (d.y < -margin)         d.y += cssH + margin * 2;
        if (d.y > cssH + margin)   d.y -= cssH + margin * 2;
      }

      // In-place update — no object allocation per frame
      pm.x = m.x;
      pm.y = m.y;

      // ── Render pass ─────────────────────────────────────────────────────
      // Set shared text properties once for entire frame
      ctx.textAlign    = "center";
      ctx.textBaseline = "middle";

      // Phase 1 — batch render all dots at resting size in one draw state.
      // Active dots get overwritten in phase 2.
      ctx.font      = `400 ${BASE_SIZE}px Inter, sans-serif`;
      ctx.fillStyle = "rgba(100,116,139,0.18)";
      for (const d of dots.current) {
        ctx.fillText(d.currency, d.x, d.y);
      }

      // Phase 2 — glass + magnified text for dots near cursor/touch.
      // Skip sqrt for every dot: compare squared distance against INFLUENCE_SQ.
      for (const d of dots.current) {
        const dx    = m.x - d.x;
        const dy    = m.y - d.y;
        const dist2 = dx * dx + dy * dy;
        if (dist2 >= INFLUENCE_SQ) continue; // fast path — no sqrt

        const dist  = Math.sqrt(dist2);      // sqrt only for active dots (~3–6 max)
        const scale = (1 - dist / INFLUENCE) ** 1.6;
        if (scale <= 0.06) continue;

        const t  = Math.min((scale - 0.06) / 0.94, 1); // computed once, used throughout
        const fs = BASE_SIZE + scale * (MAX_SIZE - BASE_SIZE);
        const tw = d.baseW * (fs / BASE_SIZE);
        const br = Math.max(tw / 2, fs * 0.5) + fs * 0.52;

        const toMouse = Math.atan2(dy, dx); // reuse dx/dy already computed
        const hlX = d.x - Math.cos(toMouse) * br * 0.32;
        const hlY = d.y - Math.sin(toMouse) * br * 0.32;

        // 1. Drop shadow — radial gradient instead of ctx.filter
        //    Eliminates save()/restore() + GPU compositing layer change per dot.
        if (t > 0.2) {
          const shadow = ctx.createRadialGradient(
            d.x, d.y + br * 0.3, 0,
            d.x, d.y + br * 0.3, br * 1.1,
          );
          shadow.addColorStop(0, `rgba(15,43,76,${t * 0.12})`);
          shadow.addColorStop(1, "rgba(15,43,76,0)");
          ctx.beginPath();
          ctx.arc(d.x, d.y + br * 0.3, br * 1.1, 0, Math.PI * 2);
          ctx.fillStyle = shadow;
          ctx.fill();
        }

        // 2. Frosted glass body
        ctx.beginPath();
        ctx.arc(d.x, d.y, br, 0, Math.PI * 2);
        ctx.fillStyle = `rgba(205,220,238,${t * 0.48})`;
        ctx.fill();

        // 3. Cursor-reactive specular blob
        const hl = ctx.createRadialGradient(hlX, hlY, 0, d.x, d.y, br);
        hl.addColorStop(0,    `rgba(255,255,255,${t * 0.92})`);
        hl.addColorStop(0.38, `rgba(255,255,255,${t * 0.22})`);
        hl.addColorStop(1,    "rgba(255,255,255,0)");
        ctx.beginPath();
        ctx.arc(d.x, d.y, br, 0, Math.PI * 2);
        ctx.fillStyle = hl;
        ctx.fill();

        // 4. Geometric crescent clipped to bubble
        ctx.save();
        ctx.beginPath();
        ctx.arc(d.x, d.y, br, 0, Math.PI * 2);
        ctx.clip();
        const cAngle = toMouse + Math.PI;
        const cX = d.x + Math.cos(cAngle) * br * 0.1;
        const cY = d.y + Math.sin(cAngle) * br * 0.1;
        ctx.beginPath();
        ctx.arc(cX, cY, br * 0.82, cAngle - 0.9, cAngle + 0.9);
        ctx.strokeStyle = `rgba(255,255,255,${t * 0.65})`;
        ctx.lineWidth   = br * 0.13;
        ctx.stroke();
        ctx.restore();

        // 5. Refraction edge
        const edge = ctx.createRadialGradient(d.x, d.y, br * 0.7, d.x, d.y, br);
        edge.addColorStop(0, "rgba(15,43,76,0)");
        edge.addColorStop(1, `rgba(15,43,76,${t * 0.11})`);
        ctx.beginPath();
        ctx.arc(d.x, d.y, br, 0, Math.PI * 2);
        ctx.fillStyle = edge;
        ctx.fill();

        // 6. Outer rim
        ctx.beginPath();
        ctx.arc(d.x, d.y, br - 0.5, 0, Math.PI * 2);
        ctx.strokeStyle = `rgba(255,255,255,${t * 0.8})`;
        ctx.lineWidth   = 1;
        ctx.stroke();

        // 7. Currency text — Math.round(fs) avoids float noise in font string cache
        ctx.font = `400 ${Math.round(fs)}px Inter, sans-serif`;
        ctx.fillStyle = `rgba(200,80,80,${t * 0.07})`;
        ctx.fillText(d.currency, d.x - 0.7, d.y + 0.2);
        ctx.fillStyle = `rgba(60,100,220,${t * 0.07})`;
        ctx.fillText(d.currency, d.x + 0.7, d.y - 0.2);
        ctx.fillStyle = `rgba(15,43,76,${0.45 + scale * 0.55})`;
        ctx.fillText(d.currency, d.x, d.y);
      }

      raf.current = requestAnimationFrame(draw);
    }

    // ── Pointer helpers ─────────────────────────────────────────────────
    // Rect is cached for desktop (mousemove fires at 60fps — getBoundingClientRect
    // on every event forces layout). On touch/scroll, we invalidate it so the
    // iOS Safari address-bar shift never makes coordinates stale.
    let cachedRect: DOMRect | null = null;

    function getRect(): DOMRect {
      if (!cachedRect) cachedRect = canvas.getBoundingClientRect();
      return cachedRect;
    }

    function invalidateRect() { cachedRect = null; }

    function setPointer(clientX: number, clientY: number, live = false) {
      const r = live ? canvas.getBoundingClientRect() : getRect();
      if (live) cachedRect = r; // update cache while we're here
      const x = clientX - r.left;
      const y = clientY - r.top;
      if (x >= 0 && x <= r.width && y >= 0 && y <= r.height) {
        mouse.current.x = x;
        mouse.current.y = y;
      } else {
        mouse.current.x = -9999;
        mouse.current.y = -9999;
      }
    }

    function clearPointer() {
      mouse.current.x = -9999;
      mouse.current.y = -9999;
    }

    function onMove(e: MouseEvent) { setPointer(e.clientX, e.clientY); }

    // ── Touch — always use live rect (address bar can shift the canvas) ──
    function onTouchMove(e: TouchEvent) {
      const t = e.touches[0];
      if (t) setPointer(t.clientX, t.clientY, true);
    }

    // ── Device orientation (gyroscope) ───────────────────────────────────
    let prevGamma: number | null = null;
    let prevBeta:  number | null = null;
    let isTouching = false;

    function onOrientation(e: DeviceOrientationEvent) {
      if (isTouching || e.gamma === null || e.beta === null) return;
      if (prevGamma === null) { prevGamma = e.gamma; prevBeta = e.beta!; return; }

      const dg = Math.max(-8, Math.min(8, e.gamma - prevGamma));
      const db = Math.max(-8, Math.min(8, e.beta!  - prevBeta!));
      for (const d of dots.current) {
        d.vx -= dg * GYRO_FORCE;
        d.vy -= db * GYRO_FORCE;
      }
      prevGamma = e.gamma;
      prevBeta  = e.beta;
    }

    function enableOrientation() {
      window.addEventListener("deviceorientation", onOrientation);
    }

    function onTouchStart(e: TouchEvent) {
      isTouching = true;
      const t = e.touches[0];
      if (t) setPointer(t.clientX, t.clientY, true);
    }

    // iOS 13+ requires user-gesture to request orientation permission.
    // We request once on first touch (guaranteed gesture context).
    let orientationRequested = false;
    function onFirstTouch() {
      if (orientationRequested) return;
      orientationRequested = true;
      const req = (DeviceOrientationEvent as unknown as { requestPermission?: () => Promise<string> }).requestPermission;
      if (typeof req === "function") {
        req().then(state => { if (state === "granted") enableOrientation(); }).catch(() => {});
      } else {
        enableOrientation(); // Android / older iOS — no permission needed
      }
    }

    function onTouchEnd() {
      isTouching = false;
      clearPointer();
    }

    function onVisibility() {
      if (document.hidden) {
        running = false;
        cancelAnimationFrame(raf.current);
      } else if (!reduceMotion) {
        running = true;
        draw();
      }
    }

    // ── ResizeObserver ────────────────────────────────────────────────────
    // IntersectionObserver intentionally omitted: it has an iOS Safari bug
    // where the initial callback can fire isIntersecting=false, permanently
    // killing the RAF loop. visibilitychange is sufficient for tab-hide pausing.
    const ro = new ResizeObserver(debouncedResize);
    ro.observe(canvas.parentElement!);

    window.addEventListener("mousemove",          onMove);
    window.addEventListener("touchmove",          onTouchMove,   { passive: true });
    window.addEventListener("touchstart",         onTouchStart,  { passive: true });
    window.addEventListener("touchstart",         onFirstTouch,  { once: true, passive: true });
    window.addEventListener("touchend",           onTouchEnd);
    window.addEventListener("touchcancel",        onTouchEnd);
    window.addEventListener("scroll",             invalidateRect, { passive: true });
    document.addEventListener("visibilitychange", onVisibility);

    resize();

    // For reduce-motion users: render one static frame (dots visible, no loop)
    if (reduceMotion) {
      ctx.textAlign    = "center";
      ctx.textBaseline = "middle";
      ctx.font         = `400 ${BASE_SIZE}px Inter, sans-serif`;
      ctx.fillStyle    = "rgba(100,116,139,0.18)";
      for (const d of dots.current) ctx.fillText(d.currency, d.x, d.y);
    } else {
      draw();
    }

    return () => {
      running = false;
      cancelAnimationFrame(raf.current);
      clearTimeout(resizeTimer);
      ro.disconnect();
      window.removeEventListener("mousemove",          onMove);
      window.removeEventListener("touchmove",          onTouchMove);
      window.removeEventListener("touchstart",         onTouchStart);
      window.removeEventListener("touchstart",         onFirstTouch);
      window.removeEventListener("touchend",           onTouchEnd);
      window.removeEventListener("touchcancel",        onTouchEnd);
      window.removeEventListener("scroll",             invalidateRect);
      window.removeEventListener("deviceorientation",  onOrientation);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      style={{
        position: "absolute",
        inset: 0,
        width: "100%",
        height: "100%",
        pointerEvents: "none",
        zIndex: 0,
      }}
    />
  );
}
