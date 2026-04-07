import { ImageResponse } from "next/og";

export const dynamic = "force-static";
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default function Image() {
  return new ImageResponse(
    (
      <div
        style={{
          background: "#0F2B4C",
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          alignItems: "flex-start",
          justifyContent: "center",
          padding: "88px 96px",
          fontFamily: "system-ui, sans-serif",
        }}
      >
        {/* Subtle radial glow */}
        <div
          style={{
            position: "absolute",
            top: -100,
            right: -100,
            width: 600,
            height: 600,
            borderRadius: "50%",
            background: "radial-gradient(circle, rgba(26,127,109,0.18) 0%, transparent 70%)",
          }}
        />

        {/* Wordmark */}
        <div
          style={{
            fontSize: 36,
            fontWeight: 700,
            color: "rgba(255,255,255,0.5)",
            letterSpacing: "-0.02em",
            marginBottom: 40,
          }}
        >
          Raydar
        </div>

        {/* Headline */}
        <div
          style={{
            fontSize: 72,
            fontWeight: 700,
            color: "#ffffff",
            lineHeight: 1.05,
            letterSpacing: "-0.03em",
            maxWidth: 880,
          }}
        >
          Every transaction. Every currency. One app.
        </div>

        {/* Tagline */}
        <div
          style={{
            marginTop: 32,
            fontSize: 26,
            color: "rgba(255,255,255,0.5)",
            fontWeight: 400,
          }}
        >
          Privacy-first personal finance — no bank login, ever.
        </div>

        {/* Domain */}
        <div
          style={{
            position: "absolute",
            bottom: 56,
            right: 96,
            fontSize: 20,
            color: "rgba(255,255,255,0.25)",
            letterSpacing: "0.04em",
          }}
        >
          raydarhq.com
        </div>
      </div>
    ),
    { ...size }
  );
}
