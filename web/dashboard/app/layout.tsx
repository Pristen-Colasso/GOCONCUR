// web/dashboard/app/layout.tsx
import type { Metadata } from "next";
import { Inter } from "next/font/google";
import Link from "next/link";
import "./globals.css";

const inter = Inter({ 
  subsets: ["latin"],
  variable: "--font-inter",
});

export const metadata: Metadata = {
  title: "Goconcur Dashboard",
  description: "Go Concurrency Intelligence & Diagnostics Platform",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="dark">
      <body className={`${inter.variable} font-sans bg-gray-950 text-gray-100 min-h-screen`}>
        <div className="flex flex-col min-h-screen">
          <header className="border-b border-gray-800 bg-gray-900/50 backdrop-blur sticky top-0 z-10">
            <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <div className="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center font-bold text-white">
                  G
                </div>
                <h1 className="text-xl font-semibold tracking-tight">Goconcur</h1>
              </div>
              <nav className="flex gap-4 text-sm font-medium text-gray-400">
                <Link href="/" className="text-white hover:text-blue-400 transition-colors">Overview</Link>
                <Link href="/diagnose" className="hover:text-blue-400 transition-colors">Diagnostics</Link>
                <Link href="/snapshots" className="hover:text-blue-400 transition-colors">Snapshots</Link>
              </nav>
            </div>
          </header>
          <main className="flex-1 max-w-7xl mx-auto w-full px-4 sm:px-6 lg:px-8 py-8">
            {children}
          </main>
        </div>
      </body>
    </html>
  );
}