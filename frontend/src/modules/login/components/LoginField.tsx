import React from 'react'
import { cn } from '@/utils/cn'

export interface LoginFieldProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string
  trailing?: React.ReactNode
  error?: string
}

// Minimalist hairline input field for the login window
export const LoginField: React.FC<LoginFieldProps> = ({
  label,
  trailing,
  error,
  id,
  className,
  ...props
}) => {
  const inputId = id ?? label.toLowerCase().replace(/\s+/g, '-')

  return (
    <div className="group space-y-1">
      <label
        htmlFor={inputId}
        className="block text-[11px] font-normal tracking-wide text-zinc-500 transition-colors duration-200 group-focus-within:text-zinc-900"
      >
        {label}
      </label>

      <div className="relative">
        <input
          id={inputId}
          className={cn(
            'w-full rounded-2xl bg-white/70 px-3.5 py-2.5 text-sm font-light text-[#1d1d1f] placeholder-zinc-400/90',
            'border border-black/[0.08] backdrop-blur-md field-smooth',
            'hover:bg-white/85 hover:border-black/[0.14]',
            'focus:bg-white focus:border-zinc-900/70 focus:outline-none focus:ring-4 focus:ring-zinc-900/[0.07] focus:-translate-y-[0.5px]',
            trailing && 'pr-10',
            error && 'border-rose-500 hover:border-rose-500 focus:border-rose-500 focus:ring-rose-500/20',
            className
          )}
          {...props}
        />
        {trailing && (
          <div className="absolute inset-y-0 right-2.5 flex items-center">{trailing}</div>
        )}
      </div>

      {/* Render field-level validation feedback when present */}
      {error && <p className="text-xs text-rose-600 animate-panel-enter">{error}</p>}
    </div>
  )
}
