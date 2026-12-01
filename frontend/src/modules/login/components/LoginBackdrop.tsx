import React from 'react'

// Ambient layered backdrop for the login window
export const LoginBackdrop: React.FC = () => {
  return (
    <div className="fixed inset-0 pointer-events-none overflow-hidden select-none" aria-hidden="true">
      {/* Subtle architectural background depth */}
      <img
        src="https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1600&q=80"
        alt=""
        className="absolute inset-0 w-full h-full object-cover scale-110 opacity-[0.14] blur-2xl"
      />

      {/* Soft frosted ambient light orbs */}
      <div className="absolute -top-40 -left-32 w-[560px] h-[560px] rounded-full bg-white/85 blur-[120px]" />
      <div className="absolute top-1/4 -right-28 w-[520px] h-[520px] rounded-full bg-zinc-400/35 blur-[130px]" />
      <div className="absolute -bottom-32 left-1/3 w-[580px] h-[580px] rounded-full bg-slate-300/65 blur-[130px]" />

      {/* Translucent veil for uniform contrast */}
      <div className="absolute inset-0 bg-[#e6e6eb]/55 backdrop-blur-xl" />
    </div>
  )
}
