import React from 'react'
import { Building2, Sparkles } from 'lucide-react'

// Architectural showcase panel for the split login window
export const LoginShowcase: React.FC = () => {
  return (
    <aside className="relative hidden md:flex flex-col justify-between overflow-hidden rounded-[24px] p-8 lg:p-10 min-h-[560px] select-none ring-1 ring-inset ring-white/20">
      {/* Background architectural wallpaper */}
      <img
        src="https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1600&q=85"
        alt="Arquitectura residencial moderna"
        className="absolute inset-0 w-full h-full object-cover scale-[1.03] transition-transform duration-1000 ease-out blur-[2.5px]"
      />

      {/* Atmospheric gradient overlay for legible thin typography */}
      <div className="absolute inset-0 bg-gradient-to-t from-zinc-950/85 via-zinc-950/30 to-zinc-950/25" />
      <div className="absolute inset-0 bg-gradient-to-br from-white/[0.08] via-transparent to-black/30" />

      {/* Top frosted brand pill */}
      <div className="relative z-10 flex items-center justify-between">
        <div className="inline-flex items-center gap-2.5 px-3.5 py-1.5 rounded-full bg-white/12 backdrop-blur-md border border-white/20 text-white/95 shadow-[inset_0_1px_0_rgba(255,255,255,0.2)]">
          <Building2 className="w-3.5 h-3.5 stroke-[1.6]" />
          <span className="text-[11px] font-light tracking-[0.2em] uppercase">
            Kairo<span className="text-white/65">State</span>
          </span>
        </div>
        <span className="text-[11px] font-bold tracking-[0.2em] uppercase text-white/95 flex items-center gap-2">
          inmobiliaria
        </span>

      </div>

      {/* Bottom editorial headline and glass highlights */}
      <div className="relative z-10 space-y-6">
        <div className="space-y-3">
          <h2 className="text-3xl lg:text-[38px] leading-[1.12] font-bold tracking-[-0.03em] text-white drop-shadow-xs">
            Espacios pensados
            <br />
            <span className="bg-gradient-to-r from-white via-zinc-200 to-zinc-400 bg-clip-text text-transparent font-light">
              con precisión.
            </span>
          </h2>

          <p className="text-sm font-light text-zinc-200/80 max-w-sm leading-relaxed">
            Administra, publica y presenta propiedades exclusivas desde una interfaz limpia y moderna.
          </p>
        </div>

        <div className="grid grid-cols-2 gap-3 pt-2">
          <div className="rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 px-4 py-3 shadow-[inset_0_1px_0_rgba(255,255,255,0.16)]">
            <p className="text-[10px] font-light uppercase tracking-[0.16em] text-zinc-300/80">
              Catálogo
            </p>
            <p className="mt-1 text-sm font-light text-white">
              Residencial &amp; Premium
            </p>
          </div>

          <div className="rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 px-4 py-3 shadow-[inset_0_1px_0_rgba(255,255,255,0.16)]">
            <p className="text-[10px] font-light uppercase tracking-[0.16em] text-zinc-300/80">
              Plataforma
            </p>
            <p className="mt-1 text-sm font-light text-white">
              Gestión Inteligente
            </p>
          </div>
        </div>
      </div>
    </aside>
  )
}
