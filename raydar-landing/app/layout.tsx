import type { Metadata } from "next";
import { Inter, Playfair_Display } from "next/font/google";
import Nav from "@/components/Nav";
import Footer from "@/components/Footer";
import "./globals.css";

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-inter",
  display: "swap",
});

const playfair = Playfair_Display({
  subsets: ["latin"],
  variable: "--font-playfair",
  weight: ["400", "500", "600", "700"],
  style: ["normal", "italic"],
  display: "swap",
});

export const metadata: Metadata = {
  metadataBase: new URL("https://raydarhq.com"),
  title: {
    default: "Raydar — Track spending from your inbox. No bank login.",
    template: "%s | Raydar",
  },
  description:
    "Raydar reads your transaction emails to give you a clear spending overview. Privacy-first personal finance — no bank credentials, no credential sharing, ever.",
  authors: [{ name: "Raydar Ltd" }],
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "https://raydarhq.com",
    siteName: "Raydar",
    title: "Raydar — Track spending from your inbox. No bank login.",
    description:
      "Privacy-first personal finance. Raydar reads your transaction emails — no bank credentials, no credential sharing, ever.",
  },
  twitter: {
    card: "summary_large_image",
    title: "Raydar — Track spending from your inbox. No bank login.",
    description:
      "Privacy-first personal finance. No bank credentials. No credential sharing. Ever.",
  },
  icons: {
    icon: "/logo.png",
    apple: "/logo.png",
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      "max-video-preview": -1,
      "max-image-preview": "large",
      "max-snippet": -1,
    },
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className={`${inter.variable} ${playfair.variable}`}>
      <body>
        <Nav />
        <main>{children}</main>
        <Footer />
      </body>
    </html>
  );
}
