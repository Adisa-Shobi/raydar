import type { Metadata } from "next";
import styles from "../legal.module.css";

export const metadata: Metadata = {
  title: "Terms of Service",
  description: "The terms governing your use of the Raydar service.",
  alternates: { canonical: "https://raydarhq.com/terms" },
};

const LAST_UPDATED = "6 April 2026";

const TOC = [
  { id: "acceptance", label: "Acceptance" },
  { id: "service", label: "What the Service Is" },
  { id: "gmail", label: "Gmail Access" },
  { id: "limitations", label: "Service Limitations" },
  { id: "ai", label: "AI Accuracy" },
  { id: "responsibilities", label: "Your Responsibilities" },
  { id: "ip", label: "Intellectual Property" },
  { id: "disclaimer", label: "Disclaimer of Warranties" },
  { id: "liability", label: "Limitation of Liability" },
  { id: "termination", label: "Termination" },
  { id: "law", label: "Governing Law" },
  { id: "changes", label: "Changes to These Terms" },
  { id: "contact", label: "Contact" },
];

export default function TermsPage() {
  return (
    <section className={styles.page}>
      <div className={`container ${styles.inner}`}>

        <header className={styles.header}>
          <span className={styles.label}>Legal</span>
          <h1 className={styles.title}>Terms of Service</h1>
          <p className={styles.meta}>Last updated: {LAST_UPDATED}</p>
        </header>

        {/* Table of contents */}
        <nav className={styles.toc} aria-label="Table of contents">
          <p className={styles.tocTitle}>Contents</p>
          <ol className={styles.tocList}>
            {TOC.map((item) => (
              <li key={item.id}>
                <a href={`#${item.id}`}>{item.label}</a>
              </li>
            ))}
          </ol>
        </nav>

        <div className={styles.prose}>

          <section id="acceptance" className={styles.section}>
            <h2>1. Acceptance</h2>
            <p>
              By accessing or using Raydar ("<strong>the Service</strong>"), you agree to be bound by
              these Terms of Service. If you do not agree, do not use the Service.
            </p>
            <p>
              You must be at least 18 years old to use Raydar. By using the Service, you represent that
              you meet this requirement.
            </p>
            <p>
              These Terms form a binding agreement between you and Raydar Ltd
              ("<strong>Raydar</strong>", "<strong>we</strong>", "<strong>our</strong>").
            </p>
          </section>

          <section id="service" className={styles.section}>
            <h2>2. What the Service Is</h2>
            <p>
              Raydar is a personal finance tool that reads transaction notification emails from senders
              you configure, extracts spending data, and presents it in a categorised dashboard.
            </p>
            <p>
              Raydar is <strong>not</strong> a financial institution, bank, investment adviser, or
              regulated financial service. Nothing in the Service constitutes financial, investment, tax,
              or legal advice. You should not rely on Raydar data to make financial decisions without
              independent verification.
            </p>
          </section>

          <section id="gmail" className={styles.section}>
            <h2>3. Gmail Access</h2>
            <p>
              To use the Service, you authorise Raydar to access your Gmail inbox using Google's
              OAuth 2.0 protocol with the <code>gmail.readonly</code> scope. By granting this access:
            </p>
            <ul>
              <li>You confirm that the Gmail account belongs to you or that you have authority to connect it.</li>
              <li>You understand that Raydar queries only emails from senders you explicitly configure.</li>
              <li>You can revoke this access at any time from within Raydar or via your Google Account
                settings at{" "}
                <a href="https://myaccount.google.com/permissions" target="_blank" rel="noopener noreferrer">
                  myaccount.google.com/permissions
                </a>.
              </li>
            </ul>
            <p>
              Use of Gmail data is subject to Google's API Services User Data Policy. Data obtained via
              Gmail is used solely to provide the Raydar service and is not used for advertising or sold
              to third parties.
            </p>
          </section>

          <section id="limitations" className={styles.section}>
            <h2>4. Service Limitations</h2>
            <p>
              Raydar captures spending from email and digital receipts only. This typically covers
              online purchases, bank transaction alerts (where enabled), and subscription confirmations.
              Cash transactions, in-store purchases without digital receipts, and any transaction where
              you have not enabled email alerts will not appear in Raydar.
            </p>
            <p>
              Raydar does not guarantee completeness or accuracy of your spending picture. It is a
              convenience tool, not a complete financial record.
            </p>
          </section>

          <section id="ai" className={styles.section}>
            <h2>5. AI Accuracy</h2>
            <p>
              Raydar uses automated parsing and AI-assisted categorisation to classify transactions.
              Categories may occasionally be incorrect. You can review and correct any transaction
              directly in the app.
            </p>
            <p>
              Raydar is not liable for financial decisions made based on incorrectly categorised
              transactions. You are responsible for reviewing your dashboard and correcting errors.
            </p>
          </section>

          <section id="responsibilities" className={styles.section}>
            <h2>6. Your Responsibilities</h2>
            <p>When using Raydar, you agree not to:</p>
            <ul>
              <li>Provide false or misleading registration information.</li>
              <li>Use the Service for any unlawful purpose.</li>
              <li>Attempt to access another user's account or data.</li>
              <li>Reverse engineer, scrape, or extract data from the Service by automated means.</li>
              <li>Circumvent any security or access control measures.</li>
              <li>Interfere with the operation of the Service or its infrastructure.</li>
            </ul>
            <p>
              You are responsible for maintaining the security of your account credentials and for all
              activity that occurs under your account.
            </p>
          </section>

          <section id="ip" className={styles.section}>
            <h2>7. Intellectual Property</h2>
            <p>
              Raydar Ltd owns all rights to the Service, including its software, design, and branding.
              Nothing in these Terms grants you any rights to use Raydar's intellectual property other
              than to use the Service as intended.
            </p>
            <p>
              Your data remains yours. Raydar does not claim ownership of your transaction data, email
              content, or any personal information you provide.
            </p>
          </section>

          <section id="disclaimer" className={styles.section}>
            <h2>8. Disclaimer of Warranties</h2>
            <p>
              The Service is provided "<strong>as is</strong>" and "<strong>as available</strong>"
              without warranties of any kind, express or implied. During the current beta period, we make
              no guarantees of uptime, data accuracy, or uninterrupted availability.
            </p>
            <p>
              To the maximum extent permitted by applicable law, Raydar disclaims all implied warranties,
              including merchantability, fitness for a particular purpose, and non-infringement.
            </p>
          </section>

          <section id="liability" className={styles.section}>
            <h2>9. Limitation of Liability</h2>
            <p>
              To the maximum extent permitted by applicable law, Raydar's total liability to you for any
              claim arising from or relating to the Service is limited to the amount you paid us in the
              12 months preceding the claim, or the equivalent of one month's subscription fee, whichever
              is greater. For users on a free tier, this limit is zero.
            </p>
            <p>
              Raydar is not liable for any indirect, incidental, special, consequential, or punitive
              damages, including loss of data, loss of profits, or financial loss arising from your use
              of the Service.
            </p>
          </section>

          <section id="termination" className={styles.section}>
            <h2>10. Termination</h2>
            <p>
              You may delete your account at any time from within the app. Deletion permanently removes
              your data subject to the retention periods set out in our Privacy Policy.
            </p>
            <p>
              Raydar reserves the right to suspend or terminate your account if you materially breach
              these Terms, with or without notice depending on the severity of the breach.
            </p>
          </section>

          <section id="law" className={styles.section}>
            <h2>11. Governing Law</h2>
            <p>
              These Terms are governed by the laws of Rwanda. Any dispute arising from these Terms shall
              be subject to the exclusive jurisdiction of the courts of Rwanda.
            </p>
            <p>
              Nothing in these Terms limits any statutory rights you may have under GDPR (if you are in
              the EU or UK) or the CCPA (if you are a California resident). Those rights apply regardless
              of this governing law clause.
            </p>
          </section>

          <section id="changes" className={styles.section}>
            <h2>12. Changes to These Terms</h2>
            <p>
              We will notify you of material changes to these Terms at least 30 days before they take
              effect, via email or in-app notification. Continued use of the Service after the effective
              date constitutes acceptance of the revised Terms.
            </p>
          </section>

          <section id="contact" className={styles.section}>
            <h2>13. Contact</h2>
            <p>
              Questions about these Terms? Contact us at{" "}
              <a href="mailto:support@raydarhq.com">support@raydarhq.com</a>.
            </p>
          </section>

        </div>
      </div>
    </section>
  );
}
