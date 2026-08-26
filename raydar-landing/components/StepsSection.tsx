"use client";

import { useRef, useEffect, useCallback, useState } from "react";
import Image from "next/image";
import styles from "./StepsSection.module.css";

const STEPS = [
  {
    title: "Connect your inbox",
    desc: "Link your inbox in one tap. Read-only access, revocable at any time.",
    image: "/screenshots/inbox.webp",
    alt: "Raydar inbox connection screen",
  },
  {
    title: "Select financial services",
    desc: "Choose which senders to track: banks, merchants, and payment apps. Raydar works with any service that emails you receipts.",
    image: "/screenshots/templates.webp",
    alt: "Raydar financial service selection screen",
  },
  {
    title: "We handle the rest",
    desc: "Every transaction is parsed, categorised, and converted to your home currency automatically.",
    image: "/screenshots/scan.webp",
    alt: "Raydar scanning and processing transactions",
  },
] as const;

export default function StepsSection() {
  const bodyRef = useRef<HTMLDivElement>(null);
  const badgeRefs = useRef<(HTMLDivElement | null)[]>(Array(STEPS.length).fill(null));
  const pathRef = useRef<SVGPathElement>(null);
  const glowRef = useRef<SVGCircleElement>(null);
  const coreRef = useRef<SVGCircleElement>(null);
  const [pathD, setPathD] = useState("");

  const computePath = useCallback(() => {
    const body = bodyRef.current;
    if (!body) return;
    const bRect = body.getBoundingClientRect();

    const pts = badgeRefs.current.map((el) => {
      if (!el) return null;
      const r = el.getBoundingClientRect();
      return { x: r.left + r.width / 2 - bRect.left, y: r.top + r.height / 2 - bRect.top };
    });

    if (pts.some((p) => !p)) return;
    const [a, b, c] = pts as { x: number; y: number }[];
    const cy1 = (a.y + b.y) / 2;
    const cy2 = (b.y + c.y) / 2;

    setPathD(
      `M ${a.x} ${a.y} C ${a.x} ${cy1} ${b.x} ${cy1} ${b.x} ${b.y}` +
        ` C ${b.x} ${cy2} ${c.x} ${cy2} ${c.x} ${c.y}`
    );
  }, []);

  useEffect(() => {
    computePath();
    const ro = new ResizeObserver(computePath);
    if (bodyRef.current) ro.observe(bodyRef.current);
    return () => ro.disconnect();
  }, [computePath]);

  // Scrub the pulse dot along the tracer path in step with scroll position
  // through the section, instead of an autonomous time-based loop.
  useEffect(() => {
    const body = bodyRef.current;
    const path = pathRef.current;
    if (!body || !path || !pathD) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const total = path.getTotalLength();
    let target = 0;
    let current = 0;
    let raf = 0;

    const computeTarget = () => {
      const rect = body.getBoundingClientRect();
      const vh = window.innerHeight;
      return Math.min(1, Math.max(0, (vh - rect.top) / rect.height));
    };

    const apply = (p: number) => {
      const pt = path.getPointAtLength(p * total);
      glowRef.current?.setAttribute("cx", String(pt.x));
      glowRef.current?.setAttribute("cy", String(pt.y));
      coreRef.current?.setAttribute("cx", String(pt.x));
      coreRef.current?.setAttribute("cy", String(pt.y));
    };

    const tick = () => {
      current += (target - current) * 0.15;
      if (Math.abs(target - current) < 0.0005) current = target;
      apply(current);
      raf = current === target ? 0 : requestAnimationFrame(tick);
    };

    const onScroll = () => {
      target = computeTarget();
      if (!raf) raf = requestAnimationFrame(tick);
    };

    target = current = computeTarget();
    apply(current);
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll, { passive: true });
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      if (raf) cancelAnimationFrame(raf);
    };
  }, [pathD]);

  return (
    <section className={styles.section} aria-label="How Raydar works">
      <div className="container">
        <div className={styles.header}>
          <span className={styles.eyebrow}>How it works</span>
          <h2 className={styles.heading}>How Raydar automates your expense tracking</h2>
          <p className={styles.sub}>Three steps between you and total spending clarity.</p>
        </div>
      </div>

      <div className={`container ${styles.body}`} ref={bodyRef}>
        {pathD && (
          <svg className={styles.svg} aria-hidden="true">
            <path ref={pathRef} d={pathD} className={styles.trail} />
            <circle ref={glowRef} r="14" className={styles.pulseGlow} />
            <circle ref={coreRef} r="5" className={styles.pulseCore} />
          </svg>
        )}

        {STEPS.map((step, i) => {
          const isLeft = i % 2 === 0; // badge on left for even rows, right for odd

          const badge = (
            <div
              ref={(el) => {
                badgeRefs.current[i] = el;
              }}
              className={styles.badge}
            >
              0{i + 1}
            </div>
          );

          const content = (
            <div className={isLeft ? styles.contentLeft : styles.contentRight}>
              {badge}
              <div className={styles.stepText}>
                <h3 className={styles.stepTitle}>{step.title}</h3>
                <p className={styles.stepDesc}>{step.desc}</p>
              </div>
            </div>
          );

          const visual = (
            <div className={styles.visual}>
              <Image
                src={step.image}
                alt={step.alt}
                width={640}
                height={1307}
                sizes="260px"
                loading="lazy"
                className={styles.screenshot}
              />
            </div>
          );

          return (
            <div key={step.title} className={styles.row}>
              <div className={`${styles.cell} ${isLeft ? styles.cellContent : styles.cellVisual}`}>
                {isLeft ? content : visual}
              </div>
              <div className={`${styles.cell} ${isLeft ? styles.cellVisual : styles.cellContent}`}>
                {isLeft ? visual : content}
              </div>
            </div>
          );
        })}
      </div>
    </section>
  );
}
