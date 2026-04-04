'use client'
import Link from 'next/link'
import { ShoppingBag, Search, Heart, User, Menu, X } from 'lucide-react'
import { useCartStore } from '@/store/cart'
import { useState } from 'react'
import { cn } from '@/lib/utils'

const navLinks = [
  { label: 'New Arrivals', href: '/products?filter=new' },
  { label: 'Men', href: '/products?category=men' },
  { label: 'Women', href: '/products?category=women' },
  { label: 'Kids', href: '/products?category=kids' },
  { label: 'Sale', href: '/products?filter=sale' },
]

export function Navbar() {
  const totalItems = useCartStore(s => s.totalItems())
  const [mobileOpen, setMobileOpen] = useState(false)

  return (
    <header className="sticky top-0 z-50 bg-white border-b border-gray-200">
      <div className="max-w-7xl mx-auto px-4 sm:px-6">
        <div className="flex items-center justify-between h-16">
          {/* Mobile menu button */}
          <button className="lg:hidden p-2" onClick={() => setMobileOpen(!mobileOpen)}>
            {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </button>

          {/* Logo */}
          <Link href="/" className="font-bold text-xl tracking-tight text-gray-900">
            AURIXYA
          </Link>

          {/* Desktop Nav */}
          <nav className="hidden lg:flex items-center gap-8">
            {navLinks.map(link => (
              <Link key={link.href} href={link.href}
                className="text-sm font-medium text-gray-600 hover:text-gray-900 transition-colors">
                {link.label}
              </Link>
            ))}
          </nav>

          {/* Actions */}
          <div className="flex items-center gap-4">
            <button className="p-2 hover:bg-gray-100 rounded-full hidden sm:block">
              <Search className="h-5 w-5 text-gray-600" />
            </button>
            <button className="p-2 hover:bg-gray-100 rounded-full hidden sm:block">
              <Heart className="h-5 w-5 text-gray-600" />
            </button>
            <Link href="/account" className="p-2 hover:bg-gray-100 rounded-full hidden sm:block">
              <User className="h-5 w-5 text-gray-600" />
            </Link>
            <Link href="/cart" className="relative p-2 hover:bg-gray-100 rounded-full">
              <ShoppingBag className="h-5 w-5 text-gray-600" />
              {totalItems > 0 && (
                <span className="absolute -top-0.5 -right-0.5 h-4 w-4 rounded-full bg-black text-white text-xs flex items-center justify-center">
                  {totalItems}
                </span>
              )}
            </Link>
          </div>
        </div>

        {/* Mobile Nav */}
        {mobileOpen && (
          <div className="lg:hidden py-4 border-t border-gray-200">
            {navLinks.map(link => (
              <Link key={link.href} href={link.href}
                className="block py-2 text-sm font-medium text-gray-600 hover:text-gray-900"
                onClick={() => setMobileOpen(false)}>
                {link.label}
              </Link>
            ))}
          </div>
        )}
      </div>
    </header>
  )
}
