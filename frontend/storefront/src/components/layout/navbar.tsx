'use client'
import Link from 'next/link'
import { ShoppingBag, Search, Heart, User, Menu, X } from 'lucide-react'
import { useCartStore } from '@/store/cart'
import { useState, useEffect } from 'react'
import { cn } from '@/lib/utils'

const navLinks = [
  { label: 'New Arrivals', href: '/products?filter=new' },
  { label: 'Men', href: '/products?category=men' },
  { label: 'Women', href: '/products?category=women' },
  { label: 'Kids', href: '/products?category=kids' },
  { label: 'Designers', href: '/products?filter=designers' },
  { label: 'Sale', href: '/products?filter=sale' },
]

export function Navbar() {
  const totalItems = useCartStore(s => s.totalItems())
  const [mobileOpen, setMobileOpen] = useState(false)
  const [scrolled, setScrolled] = useState(false)
  const [searchOpen, setSearchOpen] = useState(false)

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 60)
    window.addEventListener('scroll', onScroll)
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  return (
    <>
      {/* Top announcement bar */}
      <div className="bg-[#0A0A0A] text-[#C9A96E] text-center py-2 text-xs tracking-[0.2em] uppercase font-light">
        Complimentary shipping on orders above ₹2,999 &nbsp;·&nbsp; New Collection Now Live
      </div>

      <header className={cn(
        'sticky top-0 z-50 transition-all duration-500',
        scrolled
          ? 'bg-[#F8F5F0]/95 backdrop-blur-md shadow-sm border-b border-[#C9A96E]/20'
          : 'bg-[#F8F5F0]'
      )}>
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex items-center justify-between h-18 py-4">

            {/* Mobile menu */}
            <button className="lg:hidden p-2 -ml-2" onClick={() => setMobileOpen(!mobileOpen)}>
              {mobileOpen
                ? <X className="h-5 w-5 text-[#0A0A0A]" />
                : <Menu className="h-5 w-5 text-[#0A0A0A]" />}
            </button>

            {/* Logo */}
            <Link href="/" className="flex flex-col items-center">
              <span className="font-display text-2xl font-light tracking-[0.3em] text-[#0A0A0A] uppercase">
                Aurixya
              </span>
              <span className="text-[8px] tracking-[0.4em] text-[#C9A96E] uppercase font-light -mt-0.5">
                Fashion House
              </span>
            </Link>

            {/* Desktop Nav */}
            <nav className="hidden lg:flex items-center gap-8">
              {navLinks.map(link => (
                <Link key={link.href} href={link.href}
                  className="text-xs font-light tracking-[0.15em] uppercase text-[#0A0A0A] hover:text-[#C9A96E] transition-colors duration-300 relative group">
                  {link.label}
                  <span className="absolute -bottom-1 left-0 w-0 h-px bg-[#C9A96E] transition-all duration-300 group-hover:w-full" />
                </Link>
              ))}
            </nav>

            {/* Actions */}
            <div className="flex items-center gap-4">
              <button onClick={() => setSearchOpen(!searchOpen)}
                className="p-1.5 hover:text-[#C9A96E] transition-colors hidden sm:block">
                <Search className="h-4 w-4" />
              </button>
              <button className="p-1.5 hover:text-[#C9A96E] transition-colors hidden sm:block">
                <Heart className="h-4 w-4" />
              </button>
              <Link href="/account" className="p-1.5 hover:text-[#C9A96E] transition-colors hidden sm:block">
                <User className="h-4 w-4" />
              </Link>
              <Link href="/cart" className="relative p-1.5 hover:text-[#C9A96E] transition-colors">
                <ShoppingBag className="h-4 w-4" />
                {totalItems > 0 && (
                  <span className="absolute -top-1 -right-1 h-4 w-4 rounded-full bg-[#C9A96E] text-white text-[9px] flex items-center justify-center font-medium">
                    {totalItems}
                  </span>
                )}
              </Link>
            </div>
          </div>
        </div>

        {/* Search bar */}
        {searchOpen && (
          <div className="border-t border-[#C9A96E]/20 py-4 px-6 animate-fadeIn">
            <div className="max-w-xl mx-auto relative">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-[#8A8178]" />
              <input autoFocus type="text" placeholder="Search for products, brands..."
                className="w-full pl-10 pr-4 py-2.5 bg-transparent border-b border-[#C9A96E]/40 text-sm tracking-wide focus:outline-none focus:border-[#C9A96E] text-[#0A0A0A] placeholder-[#8A8178]" />
            </div>
          </div>
        )}

        {/* Mobile Nav */}
        {mobileOpen && (
          <div className="lg:hidden border-t border-[#C9A96E]/20 py-6 px-6 space-y-4 animate-fadeIn">
            {navLinks.map(link => (
              <Link key={link.href} href={link.href}
                className="block text-sm tracking-[0.15em] uppercase text-[#0A0A0A] hover:text-[#C9A96E] py-1"
                onClick={() => setMobileOpen(false)}>
                {link.label}
              </Link>
            ))}
          </div>
        )}
      </header>
    </>
  )
}
