import type { Metadata } from "next";
import Image from "next/image";
import CurrencyCanvas from "@/components/CurrencyCanvas";
import AnimatedSection from "@/components/AnimatedSection";
import HowSection from "@/components/HowSection";
import styles from "./page.module.css";

export const metadata: Metadata = {
  alternates: { canonical: "https://raydarhq.com" },
};

const WAITLIST_URL = "https://raydar.framer.website/";

export default function Home() {
  return (
    <>
      {/* ─── HERO ─────────────────────────────────────────────────────── */}
      <section className={styles.hero}>
        <CurrencyCanvas />
        <div className={`container ${styles.heroInner}`}>

          <div className={styles.heroContent}>
            <h1 className={styles.heroHeading}>
              Every transaction.<br />
              Every currency.<br />
              One app.
            </h1>
            <p className={styles.heroBody}>
              Raydar reads your transaction emails and updates your records
              automatically. No bank logins, no data sharing, just total
              clarity on your spending.
            </p>
            <div className={styles.heroActions}>
              <a
                href={WAITLIST_URL}
                target="_blank"
                rel="noopener noreferrer"
                className={styles.ctaButton}
              >
                Join the waitlist
              </a>
            </div>
          </div>

          <div className={styles.heroVisual}>
            <div className={styles.heroFloat}>
              <div className={styles.heroScreenshotWrap}>
                <Image
                  src="/screenshots/dashboard.webp"
                  alt="Raydar spending dashboard showing categorised transactions"
                  width={940}
                  height={1920}
                  sizes="(max-width: 900px) 260px, 352px"
                  className={styles.screenshot}
                  priority
                />
              </div>

              {/* Auto-cycling transaction toasts */}
              <div className={`${styles.txToast} ${styles.txToast1}`} aria-hidden="true">
                <span className={styles.txDot} style={{ background: "#FF6B35" }} />
                <div>
                  <p className={styles.txName}>Jumia · ₦12,500</p>
                  <p className={styles.txSub}>Receipt detected</p>
                </div>
              </div>
              <div className={`${styles.txToast} ${styles.txToast2}`} aria-hidden="true">
                <span className={styles.txDot} style={{ background: "#E31837" }} />
                <div>
                  <p className={styles.txName}>Shoprite · R245.00</p>
                  <p className={styles.txSub}>Receipt detected</p>
                </div>
              </div>
              <div className={`${styles.txToast} ${styles.txToast3}`} aria-hidden="true">
                <span className={styles.txDot} style={{ background: "#FF9500" }} />
                <div>
                  <p className={styles.txName}>Amazon · $47.99</p>
                  <p className={styles.txSub}>Receipt detected</p>
                </div>
              </div>
              <div className={`${styles.txToast} ${styles.txToast4}`} aria-hidden="true">
                <span className={styles.txDot} style={{ background: "#E6B800" }} />
                <div>
                  <p className={styles.txName}>MTN · GH₵85.00</p>
                  <p className={styles.txSub}>Receipt detected</p>
                </div>
              </div>
              <div className={`${styles.txToast} ${styles.txToast5}`} aria-hidden="true">
                <span className={styles.txDot} style={{ background: "#4A5568" }} />
                <div>
                  <p className={styles.txName}>Bolt · KSh 650</p>
                  <p className={styles.txSub}>Receipt detected</p>
                </div>
              </div>
            </div>
          </div>

        </div>
      </section>

      {/* ─── TRUST STRIP ──────────────────────────────────────────────── */}
      <section className={styles.trust}>
        <div className={`container ${styles.trustInner}`}>
          {TRUST_ITEMS.map((item, i) => (
            <span key={i} className={styles.trustGroup}>
              {i > 0 && <span className={styles.trustDot} aria-hidden="true" />}
              <span className={styles.trustLabel}>{item}</span>
            </span>
          ))}
        </div>
      </section>

      {/* ─── HOW IT WORKS ─────────────────────────────────────────────── */}
      <HowSection />

      {/* ─── FEATURES ─────────────────────────────────────────────────── */}
      <section className={styles.featuresSection}>
        <div className="container">
          <div className={styles.featuresGrid}>
            {FEATURES.map((f, i) => (
              <AnimatedSection key={i} delay={i * 80} className={styles.card}>
                <div className={styles.cardIcon} aria-hidden="true">{f.icon}</div>
                <h3 className={styles.cardTitle}>{f.title}</h3>
                <p className={styles.cardDesc}>{f.desc}</p>
              </AnimatedSection>
            ))}
          </div>
        </div>
      </section>

      {/* ─── FINAL CTA ────────────────────────────────────────────────── */}
      <section className={styles.ctaSection}>
        <div className={styles.ctaDotGrid} aria-hidden="true" />
        <div className="container">
          <AnimatedSection className={styles.ctaInner}>
            <h2 className={styles.ctaHeading}>
              One app. Every transaction.<br />Every currency.
            </h2>
            <p className={styles.ctaBody}>
              Join the waitlist and be first when we launch.
            </p>
            <a
              href={WAITLIST_URL}
              target="_blank"
              rel="noopener noreferrer"
              className={styles.ctaButton}
            >
              Join the waitlist
            </a>
          </AnimatedSection>
        </div>
      </section>
    </>
  );
}

/* ─── Data ─────────────────────────────────────────────────────────────── */

const TRUST_ITEMS = [
  "CONNECTS TO ANY EMAIL PROVIDER",
  "NO BANK LOGIN",
  "READ-ONLY ACCESS",
  "DELETE ANYTIME",
];

const FEATURES = [
  {
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="10" />
        <path d="M9 14.5c0 1.4 1.3 2.5 3 2.5s3-1.1 3-2.5c0-1.4-1.3-2-3-2s-3-.6-3-2c0-1.4 1.3-2.5 3-2.5s3 1.1 3 2.5" />
        <line x1="12" y1="7" x2="12" y2="8.5" />
        <line x1="12" y1="15.5" x2="12" y2="17" />
      </svg>
    ),
    title: "Every currency, one view",
    desc: "Multi-currency native. Raydar tracks your spending with live exchange rates for a true total balance.",
  },
  {
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M21 2v6h-6" />
        <path d="M3 12a9 9 0 0 1 15-6.7L21 8" />
        <path d="M3 22v-6h6" />
        <path d="M21 12a9 9 0 0 1-15 6.7L3 16" />
      </svg>
    ),
    title: "Always up to date",
    desc: "No more monthly manual audits. As soon as you receive an email receipt, it is already in your dashboard.",
  },
  {
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
        <path d="M7 11V7a5 5 0 0 1 10 0v4" />
      </svg>
    ),
    title: "No bank login, ever",
    desc: "Keep your banking credentials private. Raydar uses your transaction email history to build your spend profile.",
  },
  {
    icon: (
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="10" />
        <polyline points="12 6 12 12 16 14" />
      </svg>
    ),
    title: "Your full history, instantly",
    desc: "Filter by category, merchant, or date. All your past spending organised in one place.",
  },
];
