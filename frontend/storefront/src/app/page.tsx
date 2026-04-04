'use client'
import { useEffect, useState } from 'react'
import { Navbar } from '@/components/layout/navbar'
import { Footer } from '@/components/layout/footer'
import { ProductCard } from '@/components/products/product-card'
import { ArrowRight, ChevronDown } from 'lucide-react'
import Link from 'next/link'
import api from '@/lib/api'

export default function HomePage() {
  const [products, setProducts] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.get('/api/v1/products?limit=8')
      .then(res => setProducts(res.data.data?.products || []))
      .catch(() => setProducts([]))
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="min-h-screen" style={{background: 'var(--ivory)'}}>
      <Navbar />

      {/* ── HERO ──────────────────────────────────────────────────── */}
      <section className="relative min-h-[92vh] flex items-center overflow-hidden bg-[#0A0A0A]">
        {/* Background gradient */}
        <div className="absolute inset-0">
          <div className="absolute inset-0 bg-gradient-to-br from-[#0A0A0A] via-[#1a1510] to-[#0A0A0A]" />
          <div className="absolute top-0 right-0 w-1/2 h-full opacity-20"
            style={{background: 'radial-gradient(ellipse at top right, #C9A96E 0%, transparent 70%)'}} />
          <div className="absolute bottom-0 left-0 w-1/3 h-1/2 opacity-10"
            style={{background: 'radial-gradient(ellipse at bottom left, #C9A96E 0%, transparent 70%)'}} />
        </div>

        {/* Grid pattern */}
        <div className="absolute inset-0 opacity-5"
          style={{backgroundImage: 'linear-gradient(#C9A96E 1px, transparent 1px), linear-gradient(90deg, #C9A96E 1px, transparent 1px)', backgroundSize: '60px 60px'}} />

        <div className="relative max-w-7xl mx-auto px-6 py-24 w-full">
          <div className="max-w-3xl">
            {/* Badge */}
            <div className="inline-flex items-center gap-2 mb-8 animate-fadeIn" style={{animationDelay: '0.1s', opacity: 0}}>
              <div className="h-px w-8 bg-[#C9A96E]" />
              <span className="text-[#C9A96E] text-xs tracking-[0.4em] uppercase font-light">
                New Season 2025
              </span>
            </div>

            {/* Headline */}
            <h1 className="font-display text-6xl md:text-8xl font-light leading-none text-white mb-6 animate-fadeUp"
              style={{animationDelay: '0.2s', opacity: 0}}>
              Where
              <br />
              <em className="gold-shimmer not-italic">Luxury</em>
              <br />
              Meets You
            </h1>

            <p className="text-[#8A8178] text-base md:text-lg font-light leading-relaxed mb-10 max-w-lg animate-fadeUp"
              style={{animationDelay: '0.4s', opacity: 0}}>
              Curated collections from India's finest designers and global luxury brands.
              Every piece tells a story of exceptional craftsmanship.
            </p>

            <div className="flex flex-wrap gap-4 animate-fadeUp" style={{animationDelay: '0.5s', opacity: 0}}>
              <Link href="/products"
                className="group inline-flex items-center gap-3 bg-[#C9A96E] text-[#0A0A0A] px-8 py-4 text-xs tracking-[0.2em] uppercase font-medium hover:bg-[#E8D5B0] transition-all duration-300">
                Explore Collection
                <ArrowRight className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
              </Link>
              <Link href="/products?filter=new"
                className="inline-flex items-center gap-3 border border-[#C9A96E]/40 text-[#C9A96E] px-8 py-4 text-xs tracking-[0.2em] uppercase font-light hover:border-[#C9A96E] hover:bg-[#C9A96E]/10 transition-all duration-300">
                New Arrivals
              </Link>
            </div>

            {/* Stats */}
            <div className="flex gap-12 mt-16 pt-12 border-t border-white/10 animate-fadeUp"
              style={{animationDelay: '0.6s', opacity: 0}}>
              {[
                { num: '500+', label: 'Designer Brands' },
                { num: '50K+', label: 'Happy Customers' },
                { num: '10K+', label: 'Curated Pieces' },
              ].map(stat => (
                <div key={stat.label}>
                  <div className="font-display text-3xl font-light text-white">{stat.num}</div>
                  <div className="text-[#8A8178] text-xs tracking-[0.15em] uppercase mt-1">{stat.label}</div>
                </div>
              ))}
            </div>
          </div>

          {/* Decorative element */}
          <div className="absolute right-6 top-1/2 -translate-y-1/2 hidden xl:block">
            <div className="w-px h-64 bg-gradient-to-b from-transparent via-[#C9A96E]/40 to-transparent" />
            <div className="mt-4 text-[#C9A96E]/40 text-xs tracking-[0.3em] uppercase"
              style={{writingMode: 'vertical-rl', transform: 'rotate(180deg)'}}>
              Scroll to discover
            </div>
          </div>
        </div>

        {/* Scroll indicator */}
        <div className="absolute bottom-8 left-1/2 -translate-x-1/2 flex flex-col items-center gap-2 animate-fadeIn"
          style={{animationDelay: '1s', opacity: 0}}>
          <div className="w-px h-8 bg-[#C9A96E]/40" />
          <ChevronDown className="h-4 w-4 text-[#C9A96E]/40 animate-bounce" />
        </div>
      </section>

      {/* ── MARQUEE ─────────────────────────────────────────────────── */}
      <div className="bg-[#C9A96E] py-3 overflow-hidden">
        <div className="flex gap-12 animate-[marquee_20s_linear_infinite] whitespace-nowrap">
          {[...Array(6)].map((_, i) => (
            <span key={i} className="flex items-center gap-12 text-[#0A0A0A] text-xs tracking-[0.3em] uppercase font-medium">
              <span>New Arrivals</span>
              <span className="text-[#0A0A0A]/40">✦</span>
              <span>Free Shipping</span>
              <span className="text-[#0A0A0A]/40">✦</span>
              <span>Luxury Fashion</span>
              <span className="text-[#0A0A0A]/40">✦</span>
              <span>Premium Quality</span>
              <span className="text-[#0A0A0A]/40">✦</span>
            </span>
          ))}
        </div>
      </div>

      {/* ── CATEGORIES ──────────────────────────────────────────────── */}
      <section className="max-w-7xl mx-auto px-6 py-20">
        <div className="flex items-end justify-between mb-12">
          <div>
            <p className="text-[#C9A96E] text-xs tracking-[0.4em] uppercase mb-3">Shop by Category</p>
            <h2 className="font-display text-4xl md:text-5xl font-light text-[#0A0A0A]">
              Find Your Style
            </h2>
          </div>
        </div>

        <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
          {[
            { label: 'Men', desc: 'Sharp & Refined', href: '/products?category=men', bg: '#1a1a1a', color: '#F8F5F0' },
            { label: 'Women', desc: 'Elegant & Bold', href: '/products?category=women', bg: '#2d1f0e', color: '#F8F5F0' },
            { label: 'Kids', desc: 'Playful & Cute', href: '/products?category=kids', bg: '#F8F5F0', color: '#0A0A0A', border: true },
            { label: 'Sale', desc: 'Up to 70% Off', href: '/products?filter=sale', bg: '#C9A96E', color: '#0A0A0A' },
          ].map((cat, i) => (
            <Link key={cat.label} href={cat.href}
              className="group relative overflow-hidden rounded-none aspect-[3/4] flex flex-col justify-end p-6"
              style={{background: cat.bg, border: cat.border ? '1px solid #C9A96E40' : 'none'}}>
              <div className="absolute inset-0 opacity-0 group-hover:opacity-100 transition-opacity duration-500"
                style={{background: 'radial-gradient(ellipse at bottom left, rgba(201,169,110,0.2) 0%, transparent 70%)'}} />
              <div className="relative z-10">
                <p className="text-xs tracking-[0.3em] uppercase mb-1"
                  style={{color: cat.color === '#0A0A0A' ? '#8A8178' : 'rgba(248,245,240,0.5)'}}>
                  {cat.desc}
                </p>
                <h3 className="font-display text-3xl font-light" style={{color: cat.color}}>
                  {cat.label}
                </h3>
                <div className="flex items-center gap-2 mt-3 opacity-0 group-hover:opacity-100 translate-y-2 group-hover:translate-y-0 transition-all duration-300">
                  <span className="text-xs tracking-[0.2em] uppercase" style={{color: cat.color}}>Shop Now</span>
                  <ArrowRight className="h-3 w-3" style={{color: cat.color}} />
                </div>
              </div>
            </Link>
          ))}
        </div>
      </section>

      {/* ── FEATURED PRODUCTS ───────────────────────────────────────── */}
      <section className="py-20" style={{background: '#0A0A0A'}}>
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex items-end justify-between mb-12">
            <div>
              <p className="text-[#C9A96E] text-xs tracking-[0.4em] uppercase mb-3">Handpicked for You</p>
              <h2 className="font-display text-4xl md:text-5xl font-light text-white">
                Featured Pieces
              </h2>
            </div>
            <Link href="/products"
              className="hidden md:flex items-center gap-2 text-[#C9A96E] text-xs tracking-[0.2em] uppercase hover:gap-4 transition-all">
              View All <ArrowRight className="h-3 w-3" />
            </Link>
          </div>

          {loading ? (
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              {[...Array(8)].map((_, i) => (
                <div key={i} className="animate-pulse">
                  <div className="bg-white/5 rounded-none aspect-[3/4]" />
                  <div className="mt-3 space-y-2">
                    <div className="h-3 bg-white/5 rounded w-1/3" />
                    <div className="h-4 bg-white/5 rounded w-2/3" />
                    <div className="h-4 bg-white/5 rounded w-1/4" />
                  </div>
                </div>
              ))}
            </div>
          ) : products.length === 0 ? (
            <div className="text-center py-24 border border-[#C9A96E]/20">
              <div className="font-display text-6xl text-[#C9A96E]/20 mb-4">✦</div>
              <p className="text-[#8A8178] text-sm tracking-wide">No products available yet.</p>
              <p className="text-[#8A8178] text-xs mt-2">Add products from your merchant dashboard to see them here.</p>
              <Link href="http://localhost:3001"
                className="inline-flex items-center gap-2 mt-6 text-[#C9A96E] text-xs tracking-[0.2em] uppercase border border-[#C9A96E]/40 px-6 py-3 hover:bg-[#C9A96E]/10 transition-colors">
                Open Dashboard <ArrowRight className="h-3 w-3" />
              </Link>
            </div>
          ) : (
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 md:gap-6">
              {products.map(product => (
                <ProductCard key={product.id} product={product} />
              ))}
            </div>
          )}
        </div>
      </section>

      {/* ── BRAND STORY ─────────────────────────────────────────────── */}
      <section className="max-w-7xl mx-auto px-6 py-24">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-16 items-center">
          <div>
            <p className="text-[#C9A96E] text-xs tracking-[0.4em] uppercase mb-4">Our Story</p>
            <h2 className="font-display text-5xl md:text-6xl font-light text-[#0A0A0A] leading-tight mb-6">
              Crafted with
              <br />
              <em className="italic">Intention</em>
            </h2>
            <p className="text-[#8A8178] leading-relaxed mb-4 font-light">
              Aurixya was born from a belief that fashion should be both beautiful and meaningful.
              We partner with India's finest artisans and global luxury houses to bring you
              collections that transcend trends.
            </p>
            <p className="text-[#8A8178] leading-relaxed mb-8 font-light">
              Every piece in our collection is carefully curated for quality, sustainability,
              and timeless elegance.
            </p>
            <Link href="/about"
              className="inline-flex items-center gap-3 text-[#0A0A0A] text-xs tracking-[0.2em] uppercase border-b border-[#C9A96E] pb-1 hover:text-[#C9A96E] transition-colors">
              Discover Our Story <ArrowRight className="h-3 w-3" />
            </Link>
          </div>

          <div className="grid grid-cols-2 gap-4">
            {[
              { num: '2020', label: 'Founded' },
              { num: '500+', label: 'Brands' },
              { num: '50K+', label: 'Customers' },
              { num: '4.9★', label: 'Rating' },
            ].map(stat => (
              <div key={stat.label}
                className="border border-[#C9A96E]/20 p-8 flex flex-col items-center justify-center text-center hover:border-[#C9A96E]/60 transition-colors">
                <div className="font-display text-4xl font-light text-[#0A0A0A] mb-2">{stat.num}</div>
                <div className="text-[#8A8178] text-xs tracking-[0.2em] uppercase">{stat.label}</div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── NEWSLETTER ──────────────────────────────────────────────── */}
      <section className="bg-[#0A0A0A] py-20">
        <div className="max-w-2xl mx-auto px-6 text-center">
          <div className="text-[#C9A96E] text-4xl mb-6">✦</div>
          <h2 className="font-display text-4xl md:text-5xl font-light text-white mb-4">
            Join the Inner Circle
          </h2>
          <p className="text-[#8A8178] font-light mb-8 leading-relaxed">
            Be the first to know about new collections, exclusive events, and private sales.
          </p>
          <div className="flex gap-0 max-w-md mx-auto">
            <input type="email" placeholder="Your email address"
              className="flex-1 px-5 py-4 bg-white/5 border border-[#C9A96E]/30 text-white text-sm placeholder-[#8A8178] focus:outline-none focus:border-[#C9A96E] transition-colors" />
            <button className="px-6 py-4 bg-[#C9A96E] text-[#0A0A0A] text-xs tracking-[0.2em] uppercase font-medium hover:bg-[#E8D5B0] transition-colors whitespace-nowrap">
              Subscribe
            </button>
          </div>
          <p className="text-[#8A8178] text-xs mt-4">Get 15% off your first order upon subscribing</p>
        </div>
      </section>

      <Footer />
    </div>
  )
}
