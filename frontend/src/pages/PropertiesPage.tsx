import React, { useEffect, useState } from 'react'
    import type { Property, PropertyFilterParams } from '@/types/property'
    import { propertyService } from '@/services/propertyService'
    import { PropertyGrid } from '@/components/properties/PropertyGrid'
    import { PropertyFilters } from '@/components/properties/PropertyFilters'
    import { ScrollReveal } from '@/components/ui/ScrollReveal'
    import { Button } from '@/components/ui/Button'

    const ITEMS_PER_PAGE = 12

    export const PropertiesPage: React.FC = () => {
      const [properties, setProperties] = useState<Property[]>([])
      const [zones, setZones] = useState<string[]>([])
      const [page, setPage] = useState(1)
      const [total, setTotal] = useState(0)
      const [totalPages, setTotalPages] = useState(0)
      const [isLoading, setIsLoading] = useState(true)
  	const [error, setError] = useState<string | null>(null)
      const [filters, setFilters] = useState<PropertyFilterParams>({
        search: '',
  	zone: 'all',
        property_type: 'all',
      })
      const [debouncedSearch, setDebouncedSearch] = useState('')

      // Cargar zonas disponibles una sola vez.
      useEffect(() => {
        propertyService
          .getAvailableZones()
  	  .then(setZones)
          .catch(() => setZones([]))
      }, [])

  	// Debounce de 300ms para no disparar una petición en cada tecla.
      useEffect(() => {
        const timer = window.setTimeout(() => {
  		setDebouncedSearch(filters.search || '')
        }, 300)
  	return () => window.clearTimeout(timer)
      }, [filters.search])

      // Pedir solo la página actual al backend con los filtros activos.
      useEffect(() => {
        const controller = new AbortController()
        setIsLoading(true)

        propertyService
          .getAll(
            {
              search: debouncedSearch,
              zone: filters.zone,
              property_type: filters.property_type,
              max_price: filters.max_price,
              page,
              limit: ITEMS_PER_PAGE,
            },
            controller.signal
          )
          .then((data) => {
            setProperties(data.items)
            setTotal(data.total)
            setTotalPages(data.total_pages)
            setError(null)
          })
          .catch((err) => {
            if (err instanceof DOMException && err.name === 'AbortError') return
            setProperties([])
  	    setError(err instanceof Error ? err.message : 'Could not connect to the backend server')
          })
          .finally(() => {
            if (!controller.signal.aborted) {
              setIsLoading(false)
	    }
          })

  	return () => controller.abort()
  	},	[debouncedSearch, filters.zone, filters.property_type, filters.max_price, page])

      const handleFiltersChange = (newFilters: PropertyFilterParams) => {
  	setFilters(newFilters)
	setPage(1)
      }

	const handleReset = () => {
        setFilters({ search: '', zone: 'all', property_type: 'all' })
	setDebouncedSearch('')
        setPage(1)
      }

  	const goToPage = (nextPage: number) => {
        setPage(nextPage)
        window.scrollTo({ top: 0, behavior: 'smooth' })
      }

      return (
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
		<ScrollReveal variant="up">
            <div className="mb-8">
              <h1 className="text-3xl font-bold tracking-tight text-[#1d1d1f]">Catálogo de Inmuebles</h1>
  		<p	className="text-sm text-zinc-500 mt-1">
                Encuentra la casa, departamento o terreno que mejor se ajuste a tus necesidades.
              </p>
            </div>
          </ScrollReveal>

          <ScrollReveal variant="up" delay={80}>
  	    <PropertyFilters
		filters={filters}
  	      zones={zones}
  		onChange={handleFiltersChange}
              onReset={handleReset}
            />
  	  </ScrollReveal>

  		<ScrollReveal variant="fade" delay={140}>
            <div className="mb-5 min-h-[1rem] text-xs font-semibold text-zinc-500 tracking-wide uppercase">
              {!isLoading &&
  		`${total} ${total === 1 ? 'inmueble encontrado' : 'inmuebles encontrados'}`}
            </div>
          </ScrollReveal>

          {error && (
            <div className="mb-6 rounded-2xl border border-red-200 bg-red-50/90 px-4 py-3 text-sm text-red-700">
              No se pudo cargar el catálogo desde el backend (http://localhost:8080): {error}
            </div>
          )}

          <PropertyGrid properties={properties} isLoading={isLoading} />

          {!isLoading && totalPages > 1 && (
            <div className="mt-10 flex items-center justify-center gap-3">
              <Button
                variant="outline"
                disabled={page <= 1}
                onClick={() => goToPage(page - 1)}
              >
                Anterior
              </Button>
              <span className="text-sm font-medium text-zinc-600 px-2">
                Página {page} de {totalPages}
              </span>
              <Button
                variant="outline"
                disabled={page >= totalPages}
                onClick={() => goToPage(page + 1)}
              >
                Siguiente
              </Button>
            </div>
          )}
        </div>
      )
    }