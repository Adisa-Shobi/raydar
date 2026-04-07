import type { Metadata } from "next";
import { Inter, Playfair_Display } from "next/font/google";
import Nav from "@/components/Nav";
import Footer from "@/components/Footer";
import { siteUrl } from "@/lib/siteConfig";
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
  metadataBase: new URL(siteUrl),
  title: {
    default: "Raydar — Spending tracking from your transaction alerts.",
    template: "%s | Raydar",
  },
  description:
    "Turn the transaction alerts you already receive into a clear, automatic spending overview. Every purchase tracked, every currency supported.",
  authors: [{ name: "Raydar Ltd" }],
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "https://raydarhq.com",
    siteName: "Raydar",
    title: "Raydar — Spending tracking from your transaction alerts.",
    description:
      "Turn your transaction alerts into automatic spending insights. Every purchase tracked, every currency supported.",
    images: [
      {
        url: "https://raydarhq.com/opengraph-image.png",
        width: 1200,
        height: 630,
        alt: "Raydar — Spending tracking from your transaction alerts.",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "Raydar — Spending tracking from your transaction alerts.",
    description:
      "Turn transaction alerts into automatic spending insights. Every purchase, every currency, zero effort.",
    images: ["https://raydarhq.com/opengraph-image.png"],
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
