import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'Aurixya — Luxury Fashion House',
  description: 'Curated luxury fashion from India\'s finest designers',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
