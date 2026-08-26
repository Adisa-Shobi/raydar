"use client";

import { useState } from "react";
import styles from "./WaitlistForm.module.css";

type State = "idle" | "loading" | "success";

export default function WaitlistForm() {
  const [email, setEmail] = useState("");
  const [state, setState] = useState<State>("idle");
  const [error, setError] = useState("");

  function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    setEmail(e.target.value);
    if (error) setError("");
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");

    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(email)) {
      setError("Please enter a valid email address.");
      return;
    }

    setState("loading");

    try {
      const url = process.env.NEXT_PUBLIC_SHEETDB_URL;
      if (!url) throw new Error("SheetDB URL not configured");

      const res = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          data: [{ Date: new Date().toISOString(), Email: email, Platform: "android" }],
        }),
      });

      if (!res.ok) throw new Error("Submission failed");

      setState("success");
    } catch {
      setState("idle");
      setError("Something went wrong. Please try again.");
    }
  }

  if (state === "success") {
    return (
      <div className={styles.wrapper}>
        <div className={styles.success}>
          <span className={styles.successIcon} aria-hidden="true">
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none">
              <path d="M3 8.5L6.5 12L13 5" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </span>
          <div>
            <p className={styles.successTitle}>You&apos;re on the list.</p>
            <p className={styles.successBody}>We&apos;ll email you as soon as Raydar is available on Android.</p>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className={styles.wrapper}>
      <form onSubmit={handleSubmit} className={styles.form} noValidate>
        <input
          type="email"
          value={email}
          onChange={handleChange}
          placeholder="Your email address"
          aria-label="Email for Android notification"
          className={styles.input}
          autoComplete="email"
          disabled={state === "loading"}
        />
        <button
          type="submit"
          className={styles.button}
          disabled={state === "loading"}
        >
          {state === "loading" ? "Submitting…" : "Notify me on Android"}
        </button>
      </form>
      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}
    </div>
  );
}
