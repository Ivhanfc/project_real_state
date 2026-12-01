import React from 'react'
import { cn } from '@/utils/cn'

export interface LoginFieldProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string
  trailing?: React.ReactNode
}

// Minimalist hairline input field for the login window
export const LoginField: React.FC<LoginFieldProps> = ({
  label,
  trailing,
  id,
  className,
  ...props
}) => {
  const inputId = id ?? label.toLowerCase().replace(/\s+/g, '-')

  return (
    <div className="group space-y-1.5">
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
            'w-full rounded-2xl bg-white/65 px-4 py-3 text-[15px] font-light text-[#1d1d1f] placeholder-zinc-400/90',
            'border border-black/[0.08] backdrop-blur-md field-smooth',
            'hover:bg-white/80 hover:border-black/[0.14]',
            'focus:bg-white/95 focus:border-zinc-900/70 focus:outline-none focus:ring-4 focus:ring-zinc-900/[0.07]',
            trailing && 'pr-11',
            className
          )}
          {...props}
        />
        {trailing && (
          <div className="absolute inset-y-0 right-3 flex items-center">{trailing}</div>
        )}
      </div>
    </div>
  )
}
