import type { Metadata } from "next";
import Image from "next/image";
import CurrencyCanvas from "@/components/CurrencyCanvas";
import DownloadButton from "@/components/DownloadButton";
import StepsSection from "@/components/StepsSection";
import RadarSweep from "@/components/RadarSweep";
import WaitlistForm from "@/components/WaitlistForm";
import styles from "./page.module.css";

export const metadata: Metadata = {
  alternates: { canonical: "https://raydarhq.com" },
};

const TOASTS = [
  { name: "Jumia · ₦12,500", color: "#FF6B35" },
  { name: "Shoprite · R245.00", color: "#E31837" },
  { name: "Amazon · $47.99", color: "#FF9500" },
  { name: "MTN · GH₵85.00", color: "#E6B800" },
  { name: "Bolt · KSh 650", color: "#4A5568" },
];

export default function Home() {
  return (
    <>
      {/* ── HERO ─────────────────────────────────────────────────────────── */}
      <section className={styles.hero}>
        <CurrencyCanvas />
        <div className={`container ${styles.heroInner}`}>

          <div className={styles.heroContent}>
            <h1 className={styles.heroHeading}>
              All transactions,<br />
              one app.
            </h1>
            <p className={styles.heroBody}>
              Raydar reads the receipts already sitting in your inbox and
              turns them into a categorized spending dashboard, automatically.
            </p>
            <div className={styles.heroActions}>
              <DownloadButton />
              <p className={styles.heroMicroline}>
                Read-only access to Gmail. No bank login. Delete anytime.
              </p>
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
              {TOASTS.map((toast, i) => (
                <div
                  key={toast.name}
                  className={`${styles.txToast} ${styles[`txToast${i + 1}` as keyof typeof styles]}`}
                  aria-hidden="true"
                >
                  <span className={styles.txDot} style={{ background: toast.color }} />
                  <div>
                    <p className={styles.txName}>{toast.name}</p>
                    <p className={styles.txSub}>Receipt detected</p>
                  </div>
                </div>
              ))}
            </div>
          </div>

        </div>
      </section>

      {/* ── STEPS ────────────────────────────────────────────────────────── */}
      <StepsSection />

      {/* ── RADAR ────────────────────────────────────────────────────────── */}
      <RadarSweep />

      {/* ── ANDROID NOTIFY ──────────────────────────────────────────────── */}
      <section className={styles.androidNotify}>
        <div className="container">
          <div className={styles.androidNotifyCard}>
            <div className={styles.androidNotifyInner}>
              <div className={styles.androidNotifyText}>
                <div className={styles.androidNotifyIcon} aria-hidden="true">
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
                    <rect x="6" y="4" width="12" height="16" rx="2" />
                    <line x1="10" y1="18" x2="14" y2="18" />
                  </svg>
                </div>
                <div>
                  <p className={styles.androidNotifyTitle}>Not on iOS?</p>
                  <p className={styles.androidNotifyBody}>Raydar for Android is on the way — leave your email and we&apos;ll let you know.</p>
                </div>
              </div>
              <WaitlistForm />
            </div>
          </div>
        </div>
      </section>
    </>
  );
}
