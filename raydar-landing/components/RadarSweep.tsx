"use client";

import { useScrollProgress } from "@/hooks/useScrollProgress";
import DownloadButton from "./DownloadButton";
import styles from "./RadarSweep.module.css";

interface Detection {
  pass: number; // fraction of the needle's single revolution (--p) it's found at
  merchant: string;
  category: string;
  amount: string;
  runningTotal: string;
}

// Source of truth: DirectionRadar.dc.html / RadarMobile.dc.html mockups —
// f_pass 0.03 / 0.28 / 0.53, running total $8.11 → $21.39 → $69.38.
const DETECTIONS: Detection[] = [
  { pass: 0.03, merchant: "Uber", category: "Transport", amount: "₦12,500", runningTotal: "$8.11" },
  { pass: 0.28, merchant: "Woolworths", category: "Groceries", amount: "R249.00", runningTotal: "$21.39" },
  { pass: 0.53, merchant: "Netflix", category: "Subscription", amount: "$47.99", runningTotal: "$69.38" },
];

// Field is a 0–100 viewBox, hub fixed at its center. Blips sit on the same
// radius the needle sweeps, at the angle it reaches at their pass fraction —
// so the needle visibly arrives at each one rather than floating free.
const BLIP_RADIUS = 36;
function blipPosition(pass: number) {
  const angle = ((-90 + 360 * pass) * Math.PI) / 180;
  return {
    x: Number((50 + BLIP_RADIUS * Math.cos(angle)).toFixed(4)),
    y: Number((50 + BLIP_RADIUS * Math.sin(angle)).toFixed(4)),
  };
}

// Circular dot-matrix field (the mockup's own hand-placed 292/136-dot grids,
// approximated as one generated field): density and size fall off toward the
// edge, and each dot carries a --phase (0–1, same convention as the needle
// angle) so it can flash as the sweep crosses it.
function buildFieldDots() {
  const dots: { x: number; y: number; r: number; o: number; phase: number }[] = [];
  const maxR = 46;
  const pitch = 6;
  for (let gx = -maxR; gx <= maxR; gx += pitch) {
    for (let gy = -maxR; gy <= maxR; gy += pitch) {
      const d = Math.sqrt(gx * gx + gy * gy);
      if (d > maxR || d < 6) continue;
      const t = d / maxR; // 0 center → 1 edge
      const angleDeg = (Math.atan2(gy, gx) * 180) / Math.PI;
      const phase = (((angleDeg + 90) % 360) + 360) % 360 / 360;
      // Fixed precision: raw float toString() can differ by a trailing
      // digit between server (Node) and client (browser) runtimes, which
      // React treats as a hydration mismatch on these custom properties.
      dots.push({
        x: 50 + gx,
        y: 50 + gy,
        r: Number((1.4 - t * 0.9).toFixed(4)),
        o: Number((0.16 - t * 0.09).toFixed(4)),
        phase: Number(phase.toFixed(4)),
      });
    }
  }
  return dots;
}

const FIELD_DOTS = buildFieldDots();

// The Raydar logo's own dot vocabulary — three concentric rings of dots,
// radius shrinking outward — reused verbatim as the hub glyph.
function HubGlyph() {
  return (
    <svg viewBox="0 0 24 24" fill="#fff" className={styles.hubGlyph}>
      <circle cx="10" cy="10" r="1.5" /><circle cx="14" cy="10" r="1.5" />
      <circle cx="10" cy="14" r="1.5" /><circle cx="14" cy="14" r="1.5" />
      <circle cx="6.5" cy="6.25" r="1" /><circle cx="10" cy="6.25" r="1" />
      <circle cx="14" cy="6.25" r="1" /><circle cx="17.5" cy="6.25" r="1" />
      <circle cx="6.5" cy="10" r="1" /><circle cx="17.5" cy="10" r="1" />
      <circle cx="6.5" cy="14" r="1" /><circle cx="17.5" cy="14" r="1" />
      <circle cx="6.5" cy="17.75" r="1" /><circle cx="10" cy="17.75" r="1" />
      <circle cx="14" cy="17.75" r="1" /><circle cx="17.5" cy="17.75" r="1" />
      <circle cx="3.75" cy="10" r=".75" /><circle cx="3.75" cy="14" r=".75" />
      <circle cx="20.25" cy="10" r=".75" /><circle cx="20.25" cy="14" r=".75" />
      <circle cx="10" cy="3.75" r=".75" /><circle cx="14" cy="3.75" r=".75" />
      <circle cx="10" cy="20.25" r=".75" /><circle cx="14" cy="20.25" r=".75" />
    </svg>
  );
}

function MailIcon() {
  return (
    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <rect x="2" y="4" width="20" height="16" rx="2" />
      <path d="m2 7 10 6 10-6" />
    </svg>
  );
}

export default function RadarSweep() {
  const ref = useScrollProgress<HTMLElement>();

  return (
    <section ref={ref} className={styles.section} aria-label="How Raydar finds your receipts">
      <div className={styles.pin}>
        <div className="container">
          <h2 className={styles.headline}>It finds the receipts you already have.</h2>
          <div className={styles.layout}>
            <div className={styles.field} aria-hidden="true">
              <svg className={styles.dots} viewBox="0 0 100 100" preserveAspectRatio="xMidYMid meet">
                <g className={styles.rings}>
                  <circle cx="50" cy="50" r="18" />
                  <circle cx="50" cy="50" r="32" />
                  <circle cx="50" cy="50" r="45" />
                </g>
                <g className={styles.cross}>
                  <line x1="50" y1="4" x2="50" y2="96" />
                  <line x1="4" y1="50" x2="96" y2="50" />
                </g>
                {FIELD_DOTS.map((d, i) => (
                  <circle
                    key={i}
                    className={styles.matrixDot}
                    cx={d.x}
                    cy={d.y}
                    r={d.r}
                    style={{ "--o": d.o, "--phase": d.phase } as React.CSSProperties}
                  />
                ))}
              </svg>

              <div className={styles.hub}>
                <HubGlyph />
                <div className={styles.hubBadge}>
                  {DETECTIONS.map((det, i) => (
                    <span
                      key={det.merchant}
                      className={styles.hubBadgeDigit}
                      style={{ "--pass": det.pass, "--passNext": DETECTIONS[i + 1]?.pass ?? 2 } as React.CSSProperties}
                    >
                      {i + 1}
                    </span>
                  ))}
                  <span className={styles.hubBadgeDigit} style={{ "--pass": 0, "--passNext": DETECTIONS[0].pass } as React.CSSProperties}>
                    0
                  </span>
                </div>
              </div>

              <div className={styles.needle} />

              {DETECTIONS.map((det) => {
                const pos = blipPosition(det.pass);
                return (
                  <div
                    key={det.merchant}
                    className={styles.blip}
                    style={{ left: `${pos.x}%`, top: `${pos.y}%`, "--pass": det.pass } as React.CSSProperties}
                  >
                    <MailIcon />
                  </div>
                );
              })}
            </div>

            <div className={styles.panel}>
              <div className={styles.badgeWrap}>
                {DETECTIONS.map((det, i) => (
                  <span
                    key={det.merchant}
                    className={styles.badgeCount}
                    style={{ "--pass": det.pass, "--passNext": DETECTIONS[i + 1]?.pass ?? 2 } as React.CSSProperties}
                  >
                    {i + 1} receipt{i > 0 ? "s" : ""} found
                  </span>
                ))}
                <span className={styles.badgeZero} style={{ "--passNext": DETECTIONS[0].pass } as React.CSSProperties}>
                  Scanning…
                </span>
              </div>

              <div className={styles.totalWrap}>
                {DETECTIONS.map((det, i) => (
                  <span
                    key={det.merchant}
                    className={styles.total}
                    style={{ "--pass": det.pass, "--passNext": DETECTIONS[i + 1]?.pass ?? 2 } as React.CSSProperties}
                  >
                    {det.runningTotal}
                  </span>
                ))}
                <span className={styles.totalZero} style={{ "--passNext": DETECTIONS[0].pass } as React.CSSProperties}>
                  $0.00
                </span>
              </div>
              <p className={styles.currencyLine}>Across ₦, R and $ — one total.</p>

              <ul className={styles.rows}>
                {DETECTIONS.map((det) => (
                  <li key={det.merchant} className={styles.row} style={{ "--pass": det.pass } as React.CSSProperties}>
                    <span className={styles.rowMerchant}>{det.merchant}</span>
                    <span className={styles.rowCategory}>{det.category}</span>
                    <span className={styles.rowAmount}>{det.amount}</span>
                  </li>
                ))}
              </ul>

              <DownloadButton className={styles.download} />
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
