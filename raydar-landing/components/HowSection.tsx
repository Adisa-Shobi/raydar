"use client";

import { useRef, useEffect, useCallback, useState } from "react";
import Image from "next/image";
import styles from "./HowSection.module.css";

const STEPS = [
  {
    title: "Connect your inbox",
    desc: "Link your email in one tap. Read-only access, revocable at any time.",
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
];

export default function HowSection() {
  const bodyRef   = useRef<HTMLDivElement>(null);
  const badgeRefs = useRef<(HTMLDivElement | null)[]>(Array(STEPS.length).fill(null));
  const [pathD, setPathD] = useState("");

  const computePath = useCallback(() => {
    const body = bodyRef.current;
    if (!body) return;
    const bRect = body.getBoundingClientRect();

    const pts = badgeRefs.current.map(el => {
      if (!el) return null;
      const r = el.getBoundingClientRect();
      return { x: r.left + r.width / 2 - bRect.left, y: r.top + r.height / 2 - bRect.top };
    });

    if (pts.some(p => !p)) return;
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

  return (
    <section className={styles.section}>
      <div className="container">
        <div className={styles.header}>
          <span className={styles.eyebrow}>How it works</span>
          <h2 className={styles.heading}>Up and running in minutes</h2>
          <p className={styles.sub}>Three steps between you and total spending clarity.</p>
        </div>
      </div>

      <div className={`container ${styles.body}`} ref={bodyRef}>
        {/* SVG connector — desktop only */}
        {pathD && (
          <svg className={styles.svg} aria-hidden="true">
            {/* Hidden path used as motion reference */}
            <path id="raydar-connector" d={pathD} fill="none" stroke="none" />
            {/* Static trail */}
            <path d={pathD} className={styles.trail} />
            {/* Glow aura — large soft circle */}
            <circle r="14" className={styles.pulseGlow}>
              <animateMotion dur="6s" repeatCount="indefinite" calcMode="paced">
                <mpath href="#raydar-connector" />
              </animateMotion>
            </circle>
            {/* Filled core dot */}
            <circle r="5" className={styles.pulseCore}>
              <animateMotion dur="6s" repeatCount="indefinite" calcMode="paced">
                <mpath href="#raydar-connector" />
              </animateMotion>
            </circle>
          </svg>
        )}

        {STEPS.map((step, i) => {
          const isLeft = i % 2 === 0; // badge on left for even rows, right for odd

          const badge = (
            <div
              ref={el => { badgeRefs.current[i] = el; }}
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
              <div className={styles.card}>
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
            </div>
          );

          return (
            <div key={i} className={styles.row}>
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
