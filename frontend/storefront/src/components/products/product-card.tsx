'use client'
import Link from 'next/link'
import { Heart, ShoppingBag } from 'lucide-react'
import { formatCurrency, cn } from '@/lib/utils'
import { useState } from 'react'
import { useCartStore } from '@/store/cart'

interface ProductCardProps {
  product: any
}

export function ProductCard({ product }: ProductCardProps) {
  const [wishlist, setWishlist] = useState(false)
  const [added, setAdded] = useState(false)
  const addItem = useCartStore(s => s.addItem)

  const variant = product.variants?.[0]
  const price = variant?.price || 0
  const comparePrice = variant?.compare_price || 0

  function handleAddToCart(e: React.MouseEvent) {
    e.preventDefault()
    if (!variant) return
    addItem({
      id: product.id,
      product_id: product.id,
      variant_id: variant.id,
      name: product.name,
      brand: product.brand,
      image: product.images?.[0] || '',
      size: variant.size,
      color: variant.color,
      price: variant.price,
      quantity: 1,
    })
    setAdded(true)
    setTimeout(() => setAdded(false), 2000)
  }

  return (
    <Link href={`/products/${product.id}`} className="group block">
      <div className="relative overflow-hidden rounded-xl bg-gray-100 aspect-[3/4]">
        {product.images?.[0] ? (
          <img src={product.images[0]} alt={product.name}
            className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500" />
        ) : (
          <div className="w-full h-full flex items-center justify-center bg-gray-200">
            <span className="text-4xl font-bold text-gray-400">{product.name?.[0]}</span>
          </div>
        )}

        {/* Badges */}
        <div className="absolute top-3 left-3 flex flex-col gap-1">
          {comparePrice > price && (
            <span className="bg-red-500 text-white text-xs font-medium px-2 py-1 rounded-full">
              {Math.round((1 - price/comparePrice) * 100)}% OFF
            </span>
          )}
          {product.status === 'new' && (
            <span className="bg-black text-white text-xs font-medium px-2 py-1 rounded-full">NEW</span>
          )}
        </div>

        {/* Actions */}
        <div className="absolute top-3 right-3 flex flex-col gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
          <button onClick={(e) => { e.preventDefault(); setWishlist(!wishlist) }}
            className="p-2 bg-white rounded-full shadow-md hover:bg-gray-50">
            <Heart className={cn("h-4 w-4", wishlist ? "fill-red-500 text-red-500" : "text-gray-600")} />
          </button>
        </div>

        {/* Add to cart */}
        <div className="absolute bottom-0 left-0 right-0 p-3 translate-y-full group-hover:translate-y-0 transition-transform">
          <button onClick={handleAddToCart}
            className={cn(
              "w-full py-2.5 rounded-lg text-sm font-medium flex items-center justify-center gap-2 transition-colors",
              added ? "bg-green-600 text-white" : "bg-black text-white hover:bg-gray-800"
            )}>
            <ShoppingBag className="h-4 w-4" />
            {added ? 'Added!' : 'Add to Bag'}
          </button>
        </div>
      </div>

      {/* Info */}
      <div className="mt-3">
        <p className="text-xs text-gray-500 uppercase tracking-wide">{product.brand}</p>
        <p className="text-sm font-medium text-gray-900 mt-0.5 line-clamp-2">{product.name}</p>
        <div className="flex items-center gap-2 mt-1">
          <span className="text-sm font-semibold text-gray-900">{formatCurrency(price)}</span>
          {comparePrice > price && (
            <span className="text-xs text-gray-400 line-through">{formatCurrency(comparePrice)}</span>
          )}
        </div>
      </div>
    </Link>
  )
}
