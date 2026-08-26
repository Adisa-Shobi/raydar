import Image from "next/image";
import { appStoreUrl } from "@/lib/siteConfig";
import styles from "./DownloadButton.module.css";

export default function DownloadButton({ className }: { className?: string }) {
  return (
    <a
      href={appStoreUrl}
      target="_blank"
      rel="noopener noreferrer"
      className={`${styles.badge} ${className ?? ""}`}
      aria-label="Download Raydar on the App Store"
    >
      <Image src="/app-store-badge.svg" alt="" width={120} height={40} className={styles.badgeImg} />
    </a>
  );
}
