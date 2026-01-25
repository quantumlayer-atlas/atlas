import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";
import { Providers } from "./providers";

const inter = Inter({ subsets: ["latin"], variable: "--font-sans" });

export const metadata: Metadata = {
  title: "ATLAS | QuantumLayer",
  description: "Governance for Autonomous Systems - The control plane that makes agentic AI safe to deploy in banking",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className={inter.variable}>
      <body className="font-sans antialiased bg-white">
        <Providers>
          {children}
        </Providers>
      </body>
    </html>
  );
}
