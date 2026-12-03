import React, { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { Property } from '@/types/property'
import { propertyService } from '@/services/propertyService'
import { PropertyGrid } from '@/components/properties/PropertyGrid'
import { ScrollReveal } from '@/components/ui/ScrollReveal'
import { SmoothImage } from '@/components/ui/SmoothImage'
import { useAuth } from '@/context/AuthContext'
import { ArrowRight, Search } from 'lucide-react'

export const HomePage: React.FC = () => {
  const { isAgent } = useAuth()
  const [properties, setProperties] = useState<Property[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false

    // Load featured properties from the backend and handle connection failures gracefully.
    propertyService
      .getAll({ page: 1, limit: 3})
      .then((data) => {
        if (cancelled) return
        setProperties(data.items)
        setError(null)
      })
      .catch((err) => {
        if (cancelled) return
        setError(err instanceof Error ? err.message : 'Could not connect to the backend server')
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [])

  return (
    <div className="space-y-14 py-8">
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <ScrollReveal variant="scale" duration={800}>
          <div className="relative rounded-3xl overflow-hidden shadow-[0_16px_40px_rgba(0,0,0,0.22)] bg-zinc-900 group">
            <SmoothImage
              src="https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1600&q=80"
              alt="Arquitectura residencial minimalista"
              wrapperClassName="absolute inset-0 w-full h-full pointer-events-none select-none"
              placeholderClassName="from-zinc-800 via-zinc-900 to-zinc-800"
              className="w-full h-full object-cover scale-105 group-hover:scale-[1.08]"
            />
            <div className="relative z-10 rounded-3xl bg-zinc-950/45 backdrop-blur-md backdrop-saturate-150 border border-white/20 shadow-[inset_0_1px_0_rgba(255,255,255,0.2)] p-10 sm:p-16 text-center">
              <h1 className="text-4xl sm:text-6xl font-bold tracking-tight text-white mb-5 drop-shadow-sm">
                Gestión Inteligente de Propiedades
              </h1>

              <p className="text-zinc-200 text-base sm:text-lg max-w-2xl mx-auto mb-9 font-normal leading-relaxed">
                Publica y vende tu inmueble con facilidad en KairoState.
              </p>

              <div className="flex flex-col sm:flex-row items-center justify-center gap-3.5">
                <Link
                  to="/propiedades"
                  className="w-full sm:w-auto px-7 py-3 rounded-xl bg-white hover:bg-zinc-100 text-zinc-900 font-semibold text-sm transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] shadow-sm hover:shadow-lg hover:-translate-y-0.5 active:scale-[0.97] active:translate-y-0 flex items-center justify-center gap-2"
                >
                  <Search className="w-4 h-4" />
                  Explorar Catálogo
                </Link>
                {isAgent && (
                  <Link
                    to="/nueva-propiedad"
                    className="w-full sm:w-auto px-7 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white font-semibold text-sm transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] border border-white/25 hover:border-white/40 backdrop-blur-md hover:-translate-y-0.5 active:scale-[0.97] active:translate-y-0 flex items-center justify-center gap-2"
                  >
                    Publicar Inmueble
                  </Link>
                )}
              </div>
            </div>
          </div>
        </ScrollReveal>
      </section>

      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-6">
        <ScrollReveal variant="up" delay={80}>
          <div className="flex items-center justify-between mb-8">
            <div>
              <h2 className="text-2xl sm:text-3xl font-bold text-[#1d1d1f] tracking-tight">Propiedades Destacadas</h2>
              <p className="text-sm text-zinc-500 mt-1">Últimos inmuebles disponibles en el mercado</p>
            </div>
            <Link
              to="/propiedades"
              className="text-sm font-semibold text-zinc-700 hover:text-zinc-950 flex items-center gap-1.5 transition-colors duration-200 group"
            >
              Ver todas
              <ArrowRight className="w-4 h-4 transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] group-hover:translate-x-1" />
            </Link>
          </div>
        </ScrollReveal>

        {error && (
          <div className="mb-6 rounded-2xl border border-red-200 bg-red-50/90 px-4 py-3 text-sm text-red-700">
            No se pudo conectar con el servidor backend (http://localhost:8080): {error}
          </div>
        )}

        <PropertyGrid properties={properties} isLoading={loading} />
      </section>
    </div>
  )
}
