import type { Metadata } from "next";
import styles from "../legal.module.css";

export const metadata: Metadata = {
  title: "Privacy Policy",
  description: "How Raydar collects, uses, and protects your personal data.",
  alternates: { canonical: "https://raydarhq.com/privacy" },
};

const LAST_UPDATED = "13 April 2026";

const TOC = [
  { id: "controller", label: "Data Controller" },
  { id: "what-we-collect", label: "Information We Collect" },
  { id: "gmail", label: "Gmail Access" },
  { id: "how-we-use", label: "How We Use Your Data" },
  { id: "third-parties", label: "Third-Party Processing" },
  { id: "security", label: "Data Storage & Security" },
  { id: "retention", label: "Data Retention" },
  { id: "transfers", label: "Cross-Border Transfers" },
  { id: "rights", label: "Your Rights" },
  { id: "cookies", label: "Cookies" },
  { id: "children", label: "Children's Privacy" },
  { id: "changes", label: "Changes to This Policy" },
  { id: "contact", label: "Contact" },
];

export default function PrivacyPage() {
  return (
    <section className={styles.page}>
      <div className={`container ${styles.inner}`}>

        <header className={styles.header}>
          <span className={styles.label}>Legal</span>
          <h1 className={styles.title}>Privacy Policy</h1>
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

          <section id="controller" className={styles.section}>
            <h2>1. Data Controller</h2>
            <p>
              Raydar Ltd ("<strong>Raydar</strong>", "<strong>we</strong>", "<strong>our</strong>") is the data
              controller responsible for your personal data. If you have questions about this policy or how we
              handle your data, contact us at{" "}
              <a href="mailto:support@raydarhq.com">support@raydarhq.com</a>.
            </p>
          </section>

          <section id="what-we-collect" className={styles.section}>
            <h2>2. Information We Collect</h2>
            <p>We collect only what is necessary to provide the service:</p>
            <ul>
              <li>
                <strong>Account data</strong> — your name and email address when you register.
              </li>
              <li>
                <strong>Gmail OAuth token</strong> — an access token issued by Google, encrypted at rest. We
                store this to query your inbox on an ongoing basis. We never see or store your Google password.
              </li>
              <li>
                <strong>Email metadata</strong> — the sender address, subject line, and date of emails from
                senders you configure. Retained for audit purposes for 7 days, then automatically deleted.
              </li>
              <li>
                <strong>Extracted transaction data</strong> — the amount, merchant name, date, and category
                parsed from those emails. This is the core dataset powering your dashboard.
              </li>
              <li>
                <strong>Usage data</strong> — anonymised app activity (e.g. features used, error events) used
                to improve the service.
              </li>
            </ul>
            <p>
              <strong>What we never collect:</strong> raw email body content, bank account numbers, bank
              credentials, or any data from senders you have not configured.
            </p>
          </section>

          <section id="gmail" className={styles.section}>
            <h2>3. Gmail Access</h2>
            <p>
              This section is required by Google's API Services User Data Policy and explains exactly how
              Raydar uses your Gmail access.
            </p>
            <div className={styles.callout}>
              <p>
                <strong>Scope:</strong> Raydar requests the <code>gmail.readonly</code> OAuth scope.
                This is a restricted scope that gives read access to your mailbox. Google displays a
                warning about this on the consent screen — this warning reflects Google's policy for all
                apps using this scope, not Raydar's specific behaviour.
              </p>
              <p>
                <strong>What we actually query:</strong> We use Gmail's search API with a sender filter,
                e.g. <code>from:(alerts@chase.com)</code>. Only emails matching senders you explicitly
                configure are ever fetched. Emails from all other senders are never accessed — not even
                their metadata.
              </p>
              <p>
                <strong>Raw email content:</strong> Email bodies are parsed in memory to extract transaction
                fields. The raw content is never written to disk or stored in our database.
              </p>
              <p>
                <strong>Processing audit log:</strong> You can view exactly which emails Raydar accessed
                and what was extracted, directly in the app.
              </p>
              <p>
                <strong>Revoking access:</strong> You can disconnect Gmail at any time from within Raydar,
                or by visiting{" "}
                <a href="https://myaccount.google.com/permissions" target="_blank" rel="noopener noreferrer">
                  myaccount.google.com/permissions
                </a>{" "}
                and removing Raydar from the list of connected apps.
              </p>
              <p>
                <strong>Sharing of Google user data:</strong> We do not transfer or disclose your Google
                user data to third parties except as described here. Stripped transaction text (with all
                personally identifiable information removed — no email addresses, names, or account numbers)
                may be sent to <strong>OpenAI</strong> solely to categorise transactions where our template
                parser cannot identify a format. Raw email content is never transmitted to any third party.
                Google user data is not sold to or shared with any other party for any purpose.
              </p>
            </div>
            <p>
              Data obtained via the Gmail API is used solely to provide the Raydar service to you. It is
              not used for advertising, sold to third parties, or used to train machine learning models.
            </p>
          </section>

          <section id="how-we-use" className={styles.section}>
            <h2>4. How We Use Your Data</h2>
            <ul>
              <li><strong>Service delivery</strong> — to build and display your spending dashboard.</li>
              <li><strong>AI categorisation</strong> — to classify transactions into spending categories.</li>
              <li><strong>Security</strong> — to detect suspicious activity and protect your account.</li>
              <li><strong>Legal obligations</strong> — to comply with applicable law, including responding to
                lawful requests from regulators.</li>
            </ul>
            <p>
              <strong>Legal basis (GDPR):</strong> processing is based on your consent given during sign-up,
              and on our legitimate interest in providing and improving the service.
            </p>
          </section>

          <section id="third-parties" className={styles.section}>
            <h2>5. Third-Party Processing</h2>
            <p>
              <strong>OpenAI</strong> — we use OpenAI's API to categorise transactions where our template
              parser cannot identify a format. Before sending any text to OpenAI, we strip all personally
              identifiable information (email addresses, account numbers). Only the minimum necessary text
              snippet is transmitted. Per OpenAI's API data usage policy (effective March 2023), data sent
              via the API is not used to train OpenAI models.{" "}
              <a href="https://openai.com/policies/privacy-policy" target="_blank" rel="noopener noreferrer">
                OpenAI Privacy Policy ↗
              </a>
            </p>
            <p>
              <strong>Resend</strong> — we use Resend to deliver transactional emails (account
              verification, password reset). Your email address is passed to Resend for this purpose only.
            </p>
            <p>We do not sell your personal data to any third party.</p>
            <p>
              In the event of a merger, acquisition, or sale of assets, Google user data will only be
              transferred to the acquiring entity after obtaining your explicit prior consent.
            </p>
          </section>

          <section id="security" className={styles.section}>
            <h2>6. Data Storage & Security</h2>
            <p>
              All data is stored on secure cloud infrastructure. We apply the following technical measures:
            </p>
            <ul>
              <li>AES-256-GCM encryption at rest for all sensitive fields.</li>
              <li>TLS 1.3 for all data in transit.</li>
              <li>Passwords hashed with Argon2id (OWASP recommended).</li>
              <li>OAuth tokens encrypted and stored server-side — never exposed to the client.</li>
              <li>Row-level database access controls ensuring you can only access your own data.</li>
            </ul>
          </section>

          <section id="retention" className={styles.section}>
            <h2>7. Data Retention</h2>
            <ul>
              <li><strong>Email metadata</strong> (subject, sender, date) — 7 days, then automatically deleted.</li>
              <li><strong>Extracted transaction data</strong> — retained until you delete your account.</li>
              <li><strong>Account data</strong> — retained until you delete your account, plus a 30-day grace
                period to allow for account recovery.</li>
              <li><strong>Usage data</strong> — anonymised, retained for up to 12 months.</li>
            </ul>
          </section>

          <section id="transfers" className={styles.section}>
            <h2>8. Cross-Border Data Transfers</h2>
            <p>
              Your data is stored on infrastructure within a secure cloud region. When transaction text is
              sent to OpenAI for categorisation, this constitutes a cross-border transfer to the United
              States. We mitigate this by stripping all PII before transmission and obtaining your explicit
              consent to AI processing during onboarding.
            </p>
            <p>
              For users in Rwanda, cross-border transfers are conducted in accordance with Rwanda Law
              No. 048/2018 and any applicable authorisations from the National Cyber Security Authority.
            </p>
          </section>

          <section id="rights" className={styles.section}>
            <h2>9. Your Rights</h2>
            <p>
              To exercise any of these rights, email{" "}
              <a href="mailto:support@raydarhq.com">support@raydarhq.com</a>. We target a response time of
              48 hours.
            </p>
            <p><strong>Under GDPR (EU/UK users):</strong></p>
            <ul>
              <li>Right of access — obtain a copy of your personal data.</li>
              <li>Right to rectification — correct inaccurate data.</li>
              <li>Right to erasure — delete your account and all associated data.</li>
              <li>Right to data portability — export your data as JSON or CSV.</li>
              <li>Right to restrict processing — limit how we use your data.</li>
              <li>Right to object — object to processing based on legitimate interest.</li>
              <li>Right to withdraw consent — at any time, without affecting prior processing.</li>
            </ul>
            <p><strong>Under Rwanda Law No. 048/2018:</strong></p>
            <ul>
              <li>Right to access and data portability.</li>
              <li>Right to correction of inaccurate data.</li>
              <li>Right to lodge a complaint with the Rwanda Data Protection Authority (RDPA).</li>
            </ul>
            <p><strong>Under CCPA (California residents):</strong></p>
            <ul>
              <li>Right to know what personal information is collected and how it is used.</li>
              <li>Right to delete personal information.</li>
              <li>Right to opt out of the sale of personal information. <strong>Raydar does not sell
                personal information.</strong></li>
              <li>Right to non-discrimination for exercising your privacy rights.</li>
            </ul>
          </section>

          <section id="cookies" className={styles.section}>
            <h2>10. Cookies</h2>
            <p>
              Raydar uses session cookies only — these are strictly necessary to keep you logged in and
              expire when you close your browser. We do not use tracking cookies, advertising cookies, or
              third-party analytics at this time.
            </p>
          </section>

          <section id="children" className={styles.section}>
            <h2>11. Children's Privacy</h2>
            <p>
              Raydar is not directed at anyone under the age of 18. We do not knowingly collect personal
              data from minors. If you believe a minor has provided us with personal data, please contact
              us and we will delete it promptly.
            </p>
          </section>

          <section id="changes" className={styles.section}>
            <h2>12. Changes to This Policy</h2>
            <p>
              We will notify you of material changes to this policy at least 30 days before they take
              effect, via email or an in-app notification. The "Last updated" date at the top of this page
              reflects the most recent revision.
            </p>
          </section>

          <section id="contact" className={styles.section}>
            <h2>13. Contact</h2>
            <p>
              For any privacy-related questions or to exercise your rights, contact us at{" "}
              <a href="mailto:support@raydarhq.com">support@raydarhq.com</a>.
            </p>
            <p>
              If you are unsatisfied with our response, you have the right to lodge a complaint with your
              relevant supervisory authority — the Rwanda Data Protection Authority (RDPA) for Rwandan
              residents, or your national data protection authority for EU/UK residents.
            </p>
          </section>

        </div>
      </div>
    </section>
  );
}
