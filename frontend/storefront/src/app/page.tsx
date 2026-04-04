'use client'
import { useEffect, useState } from 'react'
import { Navbar } from '@/components/layout/navbar'
import { Footer } from '@/components/layout/footer'
import { ProductCard } from '@/components/products/product-card'
import { ArrowRight, Truck, RefreshCw, Shield, Headphones } from 'lucide-react'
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
    <div className="min-h-screen bg-white">
      <Navbar />

      {/* Hero Section */}
      <section className="relative bg-gray-900 text-white overflow-hidden">
        <div className="absolute inset-0 bg-gradient-to-r from-gray-900 via-gray-800 to-gray-900" />
        <div className="relative max-w-7xl mx-auto px-4 sm:px-6 py-24 md:py-32">
          <div className="max-w-2xl">
            <p className="text-sm font-medium text-gray-400 uppercase tracking-widest mb-4">New Season</p>
            <h1 className="text-4xl md:text-6xl font-bold leading-tight mb-6">
              Dress for the
              <span className="block text-transparent bg-clip-text bg-gradient-to-r from-gray-100 to-gray-400">
                Life You Want
              </span>
            </h1>
            <p className="text-lg text-gray-300 mb-8 leading-relaxed">
              Discover premium fashion collections curated for the modern lifestyle.
              From casual to formal, find your perfect style.
            </p>
            <div className="flex flex-wrap gap-4">
              <Link href="/products"
                className="inline-flex items-center gap-2 bg-white text-gray-900 px-8 py-3 rounded-lg font-semibold hover:bg-gray-100 transition-colors">
                Shop Now <ArrowRight className="h-4 w-4" />
              </Link>
              <Link href="/products?filter=new"
                className="inline-flex items-center gap-2 border border-gray-600 text-white px-8 py-3 rounded-lg font-semibold hover:border-gray-400 transition-colors">
                New Arrivals
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Category Strips */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 py-12">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {[
            { label: 'Men', emoji: '👔', color: 'bg-blue-50', href: '/products?category=men' },
            { label: 'Women', emoji: '👗', color: 'bg-pink-50', href: '/products?category=women' },
            { label: 'Kids', emoji: '🧒', color: 'bg-yellow-50', href: '/products?category=kids' },
            { label: 'Sale', emoji: '🏷️', color: 'bg-red-50', href: '/products?filter=sale' },
          ].map(cat => (
            <Link key={cat.label} href={cat.href}
              className={`${cat.color} rounded-2xl p-6 text-center hover:shadow-md transition-shadow group`}>
              <div className="text-4xl mb-2">{cat.emoji}</div>
              <p className="font-semibold text-gray-900 group-hover:text-black">{cat.label}</p>
              <p className="text-xs text-gray-500 mt-1">Shop Now →</p>
            </Link>
          ))}
        </div>
      </section>

      {/* Featured Products */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 py-12">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h2 className="text-2xl font-bold text-gray-900">Featured Products</h2>
            <p className="text-gray-500 text-sm mt-1">Handpicked just for you</p>
          </div>
          <Link href="/products" className="text-sm font-medium text-gray-900 hover:underline flex items-center gap-1">
            View All <ArrowRight className="h-4 w-4" />
          </Link>
        </div>

        {loading ? (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {[...Array(8)].map((_, i) => (
              <div key={i} className="animate-pulse">
                <div className="bg-gray-200 rounded-xl aspect-[3/4]" />
                <div className="mt-3 space-y-2">
                  <div className="h-3 bg-gray-200 rounded w-1/3" />
                  <div className="h-4 bg-gray-200 rounded w-2/3" />
                  <div className="h-4 bg-gray-200 rounded w-1/4" />
                </div>
              </div>
            ))}
          </div>
        ) : products.length === 0 ? (
          <div className="text-center py-16 text-gray-500">
            <p>No products yet. Add products from the merchant dashboard!</p>
            <Link href="http://localhost:3001" className="mt-4 inline-block text-sm text-black underline">
              Go to Dashboard →
            </Link>
          </div>
        ) : (
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 md:gap-6">
            {products.map(product => (
              <ProductCard key={product.id} product={product} />
            ))}
          </div>
        )}
      </section>

      {/* Banner */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 py-8">
        <div className="bg-black text-white rounded-2xl p-8 md:p-12 flex flex-col md:flex-row items-center justify-between gap-6">
          <div>
            <h2 className="text-2xl md:text-3xl font-bold">Get 20% off your first order</h2>
            <p className="text-gray-300 mt-2">Sign up for exclusive deals and new arrivals</p>
          </div>
          <div className="flex gap-3 w-full md:w-auto">
            <input type="email" placeholder="Enter your email"
              className="flex-1 md:w-64 px-4 py-3 rounded-lg bg-white/10 border border-white/20 text-white placeholder-gray-400 focus:outline-none focus:border-white" />
            <button className="px-6 py-3 bg-white text-black rounded-lg font-semibold hover:bg-gray-100 transition-colors whitespace-nowrap">
              Subscribe
            </button>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 py-12">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-6">
          {[
            { icon: Truck, title: 'Free Shipping', desc: 'On orders above ₹999' },
            { icon: RefreshCw, title: 'Easy Returns', desc: '30-day return policy' },
            { icon: Shield, title: 'Secure Payment', desc: '100% secure checkout' },
            { icon: Headphones, title: '24/7 Support', desc: 'Always here to help' },
          ].map(({ icon: Icon, title, desc }) => (
            <div key={title} className="flex flex-col items-center text-center p-4">
              <div className="h-12 w-12 rounded-full bg-gray-100 flex items-center justify-center mb-3">
                <Icon className="h-6 w-6 text-gray-700" />
              </div>
              <p className="font-semibold text-gray-900 text-sm">{title}</p>
              <p className="text-xs text-gray-500 mt-1">{desc}</p>
            </div>
          ))}
        </div>
      </section>

      <Footer />
    </div>
  )
}
