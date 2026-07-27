import Image from "next/image";
import Link from "next/link";
import styles from "./Footer.module.css";

export default function Footer() {
  const year = new Date().getFullYear();

  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.inner}`}>
        <div className={styles.brand}>
          <Image src="/logo.png" alt="Raydar" width={24} height={24} className={styles.logo} />
          <span className={styles.name}>Raydar</span>
        </div>

        <nav className={styles.links} aria-label="Footer navigation">
          <Link href="/privacy/" className={styles.link}>Privacy Policy</Link>
          <span className={styles.sep} aria-hidden="true">·</span>
          <Link href="/terms/" className={styles.link}>Terms of Service</Link>
          <span className={styles.sep} aria-hidden="true">·</span>
          <a href="mailto:support@raydarhq.com" className={styles.link}>support@raydarhq.com</a>
        </nav>

        <p className={styles.copy}>© {year} Raydar Finance. All rights reserved.</p>
      </div>
    </footer>
  );
}
