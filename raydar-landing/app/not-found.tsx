import Link from "next/link";
import styles from "./not-found.module.css";

export const metadata = { title: "Page not found" };

export default function NotFound() {
  return (
    <div className={styles.wrap}>
      <span className={styles.code}>404</span>
      <h1 className={styles.heading}>Page not found</h1>
      <p className={styles.body}>
        The page you're looking for doesn't exist or has been moved.
      </p>
      <Link href="/" className={styles.cta}>
        Go home
      </Link>
    </div>
  );
}
