import Image from "next/image";
import Link from "next/link";
import DownloadButton from "./DownloadButton";
import styles from "./Nav.module.css";

export default function Nav() {
  return (
    <nav className={styles.nav} aria-label="Main navigation">
      <div className={`container ${styles.inner}`}>
        <Link href="/" className={styles.logoLink} aria-label="Raydar home">
          <Image
            src="/logo.png"
            alt="Raydar"
            width={32}
            height={32}
            className={styles.logoImg}
          />
          <span className={styles.logoText}>Raydar</span>
        </Link>
        <DownloadButton className={styles.navCta} />
      </div>
    </nav>
  );
}
