import type { Metadata } from "next";
import { Playfair_Display, Inter } from "next/font/google";
import "./globals.css";
import { SiteHeader } from "@/components/site/SiteHeader";

// Elegant display serif for headings; highly readable modern sans for body.
const display = Playfair_Display({
  variable: "--font-display",
  subsets: ["latin"],
  display: "swap",
  weight: ["500", "600", "700"],
});

const sans = Inter({
  variable: "--font-sans-body",
  subsets: ["latin"],
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "Scorsese — See your seat before you book it",
    template: "%s · Scorsese",
  },
  description:
    "An independent 3D event ticketing platform. Explore venues in 3D, preview the simulated view from any seat, and book with confidence.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${display.variable} ${sans.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col bg-midnight text-ivory">
        <SiteHeader />
        {children}
      </body>
    </html>
  );
}
