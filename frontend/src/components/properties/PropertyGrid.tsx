import React, { useEffect, useState } from 'react'
import type { Property } from '@/types/property'
import { PropertyCard } from './PropertyCard'
import { ScrollReveal } from '@/components/ui/ScrollReveal'
import { useAuth } from '@/context/AuthContext'
import { Building2 } from 'lucide-react'

export interface PropertyGridProps {
  properties: Property[]
  isLoading?: boolean
}

const LOADING_INDICATOR_DELAY_MS = 200

const DeferredLoadingSpinner: React.FC = () => {
  const [visible, setVisible] = useState(false)

  useEffect(() => {
    const timer = window.setTimeout(() => setVisible(true), LOADING_INDICATOR_DELAY_MS)
    return () => window.clearTimeout(timer)
  }, [])

  return (
    <div className="min-h-[320px] flex items-center justify-center" aria-busy="true">
      {visible && (
        <div className="text-center animate-panel-enter">
          <div className="animate-spin w-8 h-8 border-4 border-zinc-900 border-t-transparent rounded-full mx-auto" />
          <p className="text-xs text-zinc-500 mt-3">Cargando propiedades...</p>
        </div>
      )}
    </div>
  )
}

export const PropertyGrid: React.FC<PropertyGridProps> = ({ properties, isLoading }) => {
  const { isAgent } = useAuth()

  if (isLoading) {
    return <DeferredLoadingSpinner />
  }

  if (properties.length === 0) {
    return (
      <ScrollReveal variant="scale">
        <div className="text-center py-16 px-4 glass-panel rounded-2xl border-dashed border-zinc-300">
          <Building2 className="w-12 h-12 text-zinc-400 mx-auto mb-3" />
          <h3 className="text-base font-semibold text-zinc-800">No se encontraron propiedades</h3>
          <p className="text-xs text-zinc-500 mt-1 max-w-sm mx-auto">
            {isAgent
              ? 'Intenta ajustar los filtros de búsqueda o registra una nueva propiedad desde el menú superior.'
              : 'Intenta ajustar los filtros de búsqueda para encontrar más opciones disponibles.'}
          </p>
        </div>
      </ScrollReveal>
    )
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
      {properties.map((property, index) => (
        <ScrollReveal
          key={property.id}
          variant="up"
          delay={Math.min((index % 3) * 90 + Math.floor(index / 3) * 60, 420)}
          duration={700}
          className="h-full"
        >
          <PropertyCard property={property} />
        </ScrollReveal>
      ))}
    </div>
  )
}
