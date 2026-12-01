import React from 'react'
import { SmoothImage } from '@/components/ui/SmoothImage'

// Ambient layered backdrop for the login window
export const LoginBackdrop: React.FC = () => {
  return (
    <div className="fixed inset-0 pointer-events-none overflow-hidden select-none" aria-hidden="true">
      <SmoothImage
        src="https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1600&q=80"
        alt=""
        wrapperClassName="absolute inset-0 w-full h-full"
        placeholderClassName="opacity-0"
        className="w-full h-full object-cover scale-110 opacity-[0.14] blur-2xl"
      />

      <div className="absolute -top-40 -left-32 w-[560px] h-[560px] rounded-full bg-white/85 blur-[120px] animate-float-slow" />
      <div className="absolute top-1/4 -right-28 w-[520px] h-[520px] rounded-full bg-zinc-400/35 blur-[130px] animate-float-slower" />
      <div className="absolute -bottom-32 left-1/3 w-[580px] h-[580px] rounded-full bg-slate-300/65 blur-[130px] animate-float-slow" />

      <div className="absolute inset-0 bg-[#e6e6eb]/55 backdrop-blur-xl" />
    </div>
  )
}
