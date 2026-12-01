import React, { useEffect, useMemo, useState } from 'react'
import type { Property, PropertyFilterParams } from '@/types/property'
import { propertyService } from '@/services/propertyService'
import { PropertyGrid } from '@/components/properties/PropertyGrid'
import { PropertyFilters } from '@/components/properties/PropertyFilters'
import { ScrollReveal } from '@/components/ui/ScrollReveal'

export const PropertiesPage: React.FC = () => {
  const [allProperties, setAllProperties] = useState<Property[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [filters, setFilters] = useState<PropertyFilterParams>({
    search: '',
    zone: 'all',
    property_type: 'all',
  })

  useEffect(() => {
    let cancelled = false

    propertyService
      .getAll()
      .then((data) => {
        if (cancelled) return
        setAllProperties(data)
        setError(null)
      })
      .catch((err) => {
        if (cancelled) return
        setAllProperties([])
        setError(err instanceof Error ? err.message : 'Could not connect to the backend server')
      })
      .finally(() => {
        if (!cancelled) {
          setIsLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [])

  const zones = useMemo(
    () => Array.from(new Set(allProperties.map((p) => p.zone).filter(Boolean))),
    [allProperties]
  )

  const filteredProperties = useMemo(() => {
    let list = allProperties

    if (filters.search) {
      const q = filters.search.toLowerCase()
      list = list.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          p.address.toLowerCase().includes(q) ||
          p.zone.toLowerCase().includes(q)
      )
    }

    if (filters.zone && filters.zone !== 'all') {
      list = list.filter((p) => p.zone.toLowerCase() === filters.zone?.toLowerCase())
    }

    if (filters.property_type && filters.property_type !== 'all') {
      list = list.filter((p) => p.property_type === filters.property_type)
    }

    if (filters.max_price) {
      list = list.filter((p) => p.price_cents <= filters.max_price! * 100)
    }

    return list
  }, [allProperties, filters])

  const handleReset = () => {
    setFilters({ search: '', zone: 'all', property_type: 'all' })
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <ScrollReveal variant="up">
        <div className="mb-8">
          <h1 className="text-3xl font-bold tracking-tight text-[#1d1d1f]">Catálogo de Inmuebles</h1>
          <p className="text-sm text-zinc-500 mt-1">
            Encuentra la casa, departamento o terreno que mejor se ajuste a tus necesidades.
          </p>
        </div>
      </ScrollReveal>

      <ScrollReveal variant="up" delay={80}>
        <PropertyFilters
          filters={filters}
          zones={zones}
          onChange={setFilters}
          onReset={handleReset}
        />
      </ScrollReveal>

      <ScrollReveal variant="fade" delay={140}>
        <div className="mb-5 min-h-[1rem] text-xs font-semibold text-zinc-500 tracking-wide uppercase">
          {!isLoading &&
            `${filteredProperties.length} ${
              filteredProperties.length === 1 ? 'inmueble encontrado' : 'inmuebles encontrados'
            }`}
        </div>
      </ScrollReveal>

      {error && (
        <div className="mb-6 rounded-2xl border border-red-200 bg-red-50/90 px-4 py-3 text-sm text-red-700">
          No se pudo cargar el catálogo desde el backend (http://localhost:8080): {error}
        </div>
      )}

      <PropertyGrid properties={filteredProperties} isLoading={isLoading} />
    </div>
  )
}
