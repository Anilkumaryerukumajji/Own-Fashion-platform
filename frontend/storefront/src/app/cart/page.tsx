'use client'
import { Navbar } from '@/components/layout/navbar'
import { Footer } from '@/components/layout/footer'
import { useCartStore } from '@/store/cart'
import { formatCurrency, cn } from '@/lib/utils'
import { Minus, Plus, Trash2, ShoppingBag, ArrowRight } from 'lucide-react'
import Link from 'next/link'

export default function CartPage() {
  const { items, removeItem, updateQuantity, totalPrice, totalItems } = useCartStore()

  if (items.length === 0) {
    return (
      <div className="min-h-screen bg-white">
        <Navbar />
        <div className="max-w-7xl mx-auto px-4 py-24 text-center">
          <ShoppingBag className="h-16 w-16 text-gray-300 mx-auto mb-4" />
          <h1 className="text-2xl font-bold text-gray-900 mb-2">Your bag is empty</h1>
          <p className="text-gray-500 mb-8">Add items to get started</p>
          <Link href="/products"
            className="inline-flex items-center gap-2 bg-black text-white px-8 py-3 rounded-lg font-semibold hover:bg-gray-800 transition-colors">
            Continue Shopping <ArrowRight className="h-4 w-4" />
          </Link>
        </div>
        <Footer />
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-white">
      <Navbar />
      <div className="max-w-7xl mx-auto px-4 sm:px-6 py-8">
        <h1 className="text-2xl font-bold text-gray-900 mb-8">
          Shopping Bag ({totalItems()} items)
        </h1>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Items */}
          <div className="lg:col-span-2 space-y-4">
            {items.map((item) => (
              <div key={item.variant_id} className="flex gap-4 p-4 border border-gray-200 rounded-xl">
                <div className="h-24 w-20 rounded-lg bg-gray-100 flex-shrink-0 overflow-hidden">
                  {item.image ? (
                    <img src={item.image} alt={item.name} className="w-full h-full object-cover" />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center text-2xl font-bold text-gray-400">
                      {item.name?.[0]}
                    </div>
                  )}
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-xs text-gray-500 uppercase">{item.brand}</p>
                  <p className="text-sm font-medium text-gray-900 mt-0.5 line-clamp-2">{item.name}</p>
                  <p className="text-xs text-gray-500 mt-1">
                    {item.size && `Size: ${item.size}`}
                    {item.color && ` • Color: ${item.color}`}
                  </p>
                  <div className="flex items-center justify-between mt-3">
                    <div className="flex items-center gap-2">
                      <button onClick={() => updateQuantity(item.variant_id, item.quantity - 1)}
                        className="h-7 w-7 rounded-full border border-gray-300 flex items-center justify-center hover:bg-gray-100">
                        <Minus className="h-3 w-3" />
                      </button>
                      <span className="text-sm font-medium w-6 text-center">{item.quantity}</span>
                      <button onClick={() => updateQuantity(item.variant_id, item.quantity + 1)}
                        className="h-7 w-7 rounded-full border border-gray-300 flex items-center justify-center hover:bg-gray-100">
                        <Plus className="h-3 w-3" />
                      </button>
                    </div>
                    <div className="flex items-center gap-3">
                      <span className="text-sm font-semibold">{formatCurrency(item.price * item.quantity)}</span>
                      <button onClick={() => removeItem(item.variant_id)}
                        className="p-1.5 hover:bg-red-50 rounded-lg text-red-500">
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>

          {/* Order Summary */}
          <div className="lg:col-span-1">
            <div className="border border-gray-200 rounded-xl p-6 sticky top-24">
              <h2 className="text-lg font-bold text-gray-900 mb-4">Order Summary</h2>
              <div className="space-y-3 text-sm">
                <div className="flex justify-between text-gray-600">
                  <span>Subtotal ({totalItems()} items)</span>
                  <span>{formatCurrency(totalPrice())}</span>
                </div>
                <div className="flex justify-between text-gray-600">
                  <span>Shipping</span>
                  <span className={totalPrice() > 999 ? 'text-green-600' : ''}>
                    {totalPrice() > 999 ? 'FREE' : formatCurrency(99)}
                  </span>
                </div>
                {totalPrice() <= 999 && (
                  <p className="text-xs text-gray-400">Add {formatCurrency(999 - totalPrice())} more for free shipping</p>
                )}
                <div className="border-t border-gray-200 pt-3 flex justify-between font-bold text-gray-900">
                  <span>Total</span>
                  <span>{formatCurrency(totalPrice() + (totalPrice() > 999 ? 0 : 99))}</span>
                </div>
              </div>
              <Link href="/checkout"
                className="mt-6 w-full bg-black text-white py-3 rounded-lg font-semibold flex items-center justify-center gap-2 hover:bg-gray-800 transition-colors">
                Proceed to Checkout <ArrowRight className="h-4 w-4" />
              </Link>
              <Link href="/products"
                className="mt-3 w-full border border-gray-300 text-gray-700 py-3 rounded-lg font-medium flex items-center justify-center hover:bg-gray-50 transition-colors text-sm">
                Continue Shopping
              </Link>
            </div>
          </div>
        </div>
      </div>
      <Footer />
    </div>
  )
}
