import React, { useEffect, useRef, useState } from 'react'
import { cn } from '@/utils/cn'

export interface SmoothImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
  wrapperClassName?: string
  placeholderClassName?: string
}

// Smoothly decodes and fades in images with zero flash or flicker, including cached images.
export const SmoothImage: React.FC<SmoothImageProps> = ({
  src,
  alt,
  className,
  wrapperClassName,
  placeholderClassName,
  onLoad,
  onError,
  ...props
}) => {
  const imgRef = useRef<HTMLImageElement | null>(null)
  const [loadedSrc, setLoadedSrc] = useState<string | null>(null)

  const isLoaded = Boolean(src && loadedSrc === src)

  useEffect(() => {
    const img = imgRef.current
    if (!img || !src) return
    if (img.complete && img.naturalWidth > 0) {
      const raf = window.requestAnimationFrame(() => {
        setLoadedSrc(src)
      })
      return () => window.cancelAnimationFrame(raf)
    }
  }, [src])

  return (
    <div className={cn('relative overflow-hidden', wrapperClassName)}>
      <div
        aria-hidden="true"
        className={cn(
          'absolute inset-0 bg-gradient-to-br from-zinc-300/70 via-zinc-200/50 to-zinc-300/60 transition-opacity duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] pointer-events-none',
          isLoaded ? 'opacity-0' : 'opacity-100',
          placeholderClassName
        )}
      />
      <img
        ref={imgRef}
        src={src}
        alt={alt}
        decoding="async"
        onLoad={(e) => {
          if (src) setLoadedSrc(src)
          onLoad?.(e)
        }}
        onError={(e) => {
          if (src) setLoadedSrc(src)
          onError?.(e)
        }}
        className={cn(
          'transition-[opacity,transform,filter] duration-700 ease-[cubic-bezier(0.22,1,0.36,1)]',
          isLoaded ? 'opacity-100' : 'opacity-0',
          className
        )}
        {...props}
      />
    </div>
  )
}
