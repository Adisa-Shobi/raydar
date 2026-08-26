import Image from "next/image";
import Link from "next/link";
import styles from "./TrustStack.module.css";

const CARDS = [
  {
    title: "Read-only, and enforced",
    body: "Raydar's Gmail access is scoped to gmail.readonly and your email address — nothing more. If read-only wasn't granted, sign-in fails outright. There is no send, modify or compose scope anywhere in the app.",
    image: { src: "/screenshots/inbox.webp", alt: "Raydar's Gmail connection screen, showing the read-only privacy notice" },
  },
  {
    title: "No banking credentials",
    body: "Raydar never asks for your bank login, and never sees it. There's no account aggregator sitting between you and your bank — just the receipts already in your inbox.",
  },
  {
    title: "Delete anytime",
    body: "Disconnect Gmail access and remove your data from Raydar whenever you want, from inside the app.",
    image: { src: "/screenshots/scan.webp", alt: "Raydar's scan-complete screen after an inbox scan" },
  },
  {
    title: "Read exactly what we store",
    body: "The specifics are public: what Gmail access covers, and how data is stored and secured.",
    link: { href: "/privacy#gmail", label: "Read the privacy policy" },
    image: { src: "/screenshots/templates.webp", alt: "Raydar's sender-selection screen, listing exactly which senders it scans for" },
  },
] as const;

export default function TrustStack() {
  return (
    <section className={styles.section} aria-label="Privacy and trust">
      <div className="container">
        <h2 className={styles.headline}>Every safeguard, built in.</h2>
      </div>
      <div className={styles.stack} style={{ "--count": CARDS.length } as React.CSSProperties}>
        {(() => {
          let imageOrdinal = 0;
          return CARDS.map((card, i) => {
            const hasImage = "image" in card && !!card.image;
            const reverse = hasImage && imageOrdinal++ % 2 === 1;
            return (
              <div key={card.title} className={styles.card} style={{ "--i": i } as React.CSSProperties}>
                <div className="container">
                  <div className={styles.cardSurface}>
                    <div
                      className={`${styles.cardInner} ${hasImage ? styles.cardInnerWithImage : ""} ${reverse ? styles.cardReverse : ""}`}
                    >
                      <div className={styles.cardText}>
                        <h3 className={styles.cardTitle}>{card.title}</h3>
                        <p className={styles.cardBody}>{card.body}</p>
                        {"link" in card && card.link && (
                          <Link href={card.link.href} className={styles.cardLink}>
                            {card.link.label}
                          </Link>
                        )}
                      </div>
                      {hasImage && (
                        <div className={styles.cardImageWrap}>
                          <Image
                            src={card.image.src}
                            alt={card.image.alt}
                            width={640}
                            height={1307}
                            sizes="(max-width: 900px) 200px, 260px"
                            className={styles.cardImage}
                          />
                        </div>
                      )}
                    </div>
                  </div>
                </div>
              </div>
            );
          });
        })()}
      </div>
    </section>
  );
}
