import React, { useEffect, useRef, useState } from 'react'
import { useParams, Link, useNavigate } from 'react-router-dom'
import type { Property } from '@/types/property'
import type { LeadDetail, PropertyInterestSummary, PublicAgentInfo } from '@/types/user'
import { propertyService } from '@/services/propertyService'
import { authService } from '@/services/authService'
import { useAuth } from '@/context/AuthContext'
import { formatPrice, formatArea, formatPropertyType } from '@/utils/formatters'
import { validateContactMessage } from '@/validators/contactValidator'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { ScrollReveal } from '@/components/ui/ScrollReveal'
import { SmoothImage } from '@/components/ui/SmoothImage'
import {
  ArrowLeft,
  MapPin,
  Bed,
  Bath,
  Maximize2,
  Building,
  Home,
  Layers,
  Phone,
  Mail,
  CheckCircle2,
  Pencil,
  Trash2,
  Briefcase,
  Eye,
  MessageSquare,
  Flame,
  Users,
} from 'lucide-react'

export const PropertyDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { account, isAgent, isUser } = useAuth()

  const [property, setProperty] = useState<Property | null>(null)
  const [agent, setAgent] = useState<PublicAgentInfo | null>(null)
  const [leads, setLeads] = useState<LeadDetail[]>([])
  const [interestSummary, setInterestSummary] = useState<PropertyInterestSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [contactMessage, setContactMessage] = useState(
    'Hola, estoy interesado en esta propiedad y me gustaría solicitar una visita.'
  )
  const [contactSubmitting, setContactSubmitting] = useState(false)
  const [contactError, setContactError] = useState<string | null>(null)
  const [contacted, setContacted] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const trackedPropertyRef = useRef<number | null>(null)

  useEffect(() => {
    if (!id) return
    let cancelled = false

    propertyService
      .getById(Number(id))
      .then(async (data) => {
        if (cancelled) return
        setProperty(data)
        if (data?.agent_id) {
          const agentProfile = await authService.getAgentById(data.agent_id)
          if (!cancelled) {
            setAgent(agentProfile)
          }
        }
      })
      .catch(() => {
        if (!cancelled) {
          setProperty(null)
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [id])

  const canManageProperty = Boolean(isAgent && account && property && account.user_id === property.agent_id)

  // Track property view/click automatically for regular users to calculate Lead interest_level.
  useEffect(() => {
    if (!isUser || !property) return
    if (trackedPropertyRef.current === property.id) return
    trackedPropertyRef.current = property.id
    void authService.recordPropertyView(property.id)
  }, [isUser, property])

  // Load leads and interest metrics for the owning agent.
  useEffect(() => {
    if (!canManageProperty || !property) return
    let cancelled = false

    authService
      .getAgentLeads(property.id)
      .then((res) => {
        if (cancelled) return
        setLeads(res.leads || [])
        setInterestSummary(res.summary || null)
      })
      .catch(() => {
        if (!cancelled) {
          setLeads([])
          setInterestSummary(null)
        }
      })

    return () => {
      cancelled = true
    }
  }, [canManageProperty, property])

  const handleDelete = async () => {
    if (!property || !canManageProperty) return
    const confirmed = window.confirm(`¿Seguro que deseas eliminar "${property.name}"?`)
    if (!confirmed) return

    setDeleting(true)
    try {
      await propertyService.delete(property.id)
      navigate('/propiedades')
    } catch (err) {
      window.alert(err instanceof Error ? err.message : 'No se pudo eliminar la propiedad')
    } finally {
      setDeleting(false)
    }
  }

  const handleContactSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!property || !isUser) return

    // Validate the buyer message before calling the backend endpoint.
    const validationError = validateContactMessage(contactMessage)
    if (validationError) {
      setContactError(validationError)
      return
    }

    setContactSubmitting(true)
    setContactError(null)

    try {
      await authService.sendContactRequest(property.id, contactMessage.trim())
      setContacted(true)
    } catch (err) {
      setContactError(err instanceof Error ? err.message : 'No se pudo enviar tu solicitud')
    } finally {
      setContactSubmitting(false)
    }
  }

  if (loading) {
    return (
      <div className="max-w-5xl mx-auto px-4 py-20 text-center">
        <div className="animate-spin w-9 h-9 border-4 border-zinc-900 border-t-transparent rounded-full mx-auto" />
        <p className="text-xs text-zinc-500 mt-3">Cargando detalles del inmueble...</p>
      </div>
    )
  }

  if (!property) {
    return (
      <ScrollReveal variant="scale">
        <div className="max-w-md mx-auto px-4 py-20 text-center glass-panel rounded-3xl mt-8">
          <h2 className="text-lg font-bold text-[#1d1d1f]">Propiedad no encontrada</h2>
          <p className="text-xs text-zinc-500 mt-1 mb-5">
            El inmueble no existe o fue eliminado del catálogo.
          </p>
          <Link to="/propiedades">
            <Button variant="outline" size="sm">
              <ArrowLeft className="w-4 h-4 mr-1.5" /> Volver al catálogo
            </Button>
          </Link>
        </div>
      </ScrollReveal>
    )
  }

  const coverImage =
    property.property_images[0]?.url ||
    'https://images.unsplash.com/photo-1560518883-ce09059eeffa?auto=format&fit=crop&w=1200&q=80'

  const agentFullName = agent ? `${agent.first_name} ${agent.last_name}`.trim() : 'Agente no disponible'
  const agentInitials = agent
    ? `${agent.first_name.charAt(0)}${agent.last_name.charAt(0)}`.toUpperCase() || 'AG'
    : '--'

  const tierStyles = (tier: LeadDetail['interest_tier']) => {
    if (tier === 'Alto') return 'bg-emerald-500/15 text-emerald-700 border-emerald-300'
    if (tier === 'Medio') return 'bg-amber-500/15 text-amber-700 border-amber-300'
    return 'bg-zinc-200/80 text-zinc-700 border-zinc-300'
  }

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <ScrollReveal variant="fade">
        <div className="flex items-center justify-between mb-6">
          <Link
            to="/propiedades"
            className="inline-flex items-center gap-1.5 text-xs font-semibold text-zinc-700 hover:text-zinc-950 px-3.5 py-2 rounded-xl bg-white/75 hover:bg-white border border-zinc-300/80 hover:border-zinc-400 backdrop-blur-md transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] shadow-xs hover:shadow-sm hover:-translate-y-[1px] active:scale-[0.97] group"
          >
            <ArrowLeft className="w-3.5 h-3.5 transition-transform duration-300 group-hover:-translate-x-0.5" />
            Volver al catálogo
          </Link>

          {canManageProperty && (
            <div className="flex items-center gap-2">
              <Link to={`/propiedades/${property.id}/editar`}>
                <Button variant="outline" size="sm" className="gap-1.5">
                  <Pencil className="w-3.5 h-3.5 text-zinc-600" />
                  Editar
                </Button>
              </Link>
              <Button
                variant="danger"
                size="sm"
                className="gap-1.5"
                onClick={handleDelete}
                disabled={deleting}
              >
                <Trash2 className="w-3.5 h-3.5" />
                {deleting ? 'Eliminando...' : 'Eliminar'}
              </Button>
            </div>
          )}
        </div>
      </ScrollReveal>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2 space-y-6">
          <ScrollReveal variant="scale" duration={750}>
            <div className="rounded-3xl overflow-hidden glass-card aspect-video relative group bg-zinc-200/80">
              <SmoothImage
                src={coverImage}
                alt={property.name}
                wrapperClassName="w-full h-full"
                className="w-full h-full object-cover group-hover:scale-[1.03]"
              />
            </div>
          </ScrollReveal>

          <ScrollReveal variant="up" delay={80}>
            <div className="glass-panel rounded-3xl p-6 sm:p-8 space-y-3">
              <div className="flex items-center gap-2">
                <Badge variant="default" className="bg-zinc-900 text-white border-zinc-800">
                  {formatPropertyType(property.property_type)}
                </Badge>
                <Badge variant={property.is_available ? 'success' : 'default'}>
                  {property.is_available ? 'Disponible' : 'Reservado'}
                </Badge>
              </div>
              <h1 className="text-2xl sm:text-4xl font-bold text-[#1d1d1f] tracking-tight">{property.name}</h1>
              <p className="text-sm text-zinc-500 flex items-center gap-1.5">
                <MapPin className="w-4 h-4 text-zinc-400 shrink-0" />
                {property.address}, {property.zone}
              </p>
            </div>
          </ScrollReveal>

          <ScrollReveal variant="up" delay={140}>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
              <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">ÁREA TOTAL</span>
                <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                  <Maximize2 className="w-4 h-4 text-zinc-500" />
                  {formatArea(property.size_m2)}
                </div>
              </div>

              {property.property_type === 'house' && (
                <>
                  <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                    <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">HABITACIONES</span>
                    <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                      <Bed className="w-4 h-4 text-zinc-500" />
                      {property.bedrooms ?? 0}
                    </div>
                  </div>
                  <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                    <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">BAÑOS</span>
                    <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                      <Bath className="w-4 h-4 text-zinc-500" />
                      {property.bathrooms ?? 0}
                    </div>
                  </div>
                  <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                    <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">NIVELES</span>
                    <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                      <Home className="w-4 h-4 text-zinc-500" />
                      {property.levels ?? 1}
                    </div>
                  </div>
                </>
              )}

              {property.property_type === 'apartment' && (
                <>
                  <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                    <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">HABITACIONES</span>
                    <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                      <Bed className="w-4 h-4 text-zinc-500" />
                      {property.rooms ?? 0}
                    </div>
                  </div>
                  <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md">
                    <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">PISO</span>
                    <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                      <Building className="w-4 h-4 text-zinc-500" />
                      Piso {property.floor ?? 1}
                    </div>
                  </div>
                </>
              )}

              {property.property_type === 'land' && (
                <div className="p-4 rounded-2xl glass-panel-muted hover:-translate-y-0.5 hover:shadow-md col-span-2">
                  <span className="text-[10px] text-zinc-500 block font-semibold uppercase tracking-wider">PARCELAS</span>
                  <div className="flex items-center gap-1.5 mt-1.5 font-bold text-[#1d1d1f] text-base">
                    <Layers className="w-4 h-4 text-zinc-500" />
                    {property.quantity_of_parcels ?? 1} Parcela(s) habilitadas
                  </div>
                </div>
              )}
            </div>
          </ScrollReveal>

          <ScrollReveal variant="up" delay={180}>
            <div className="glass-panel rounded-3xl p-6 sm:p-8">
              <h3 className="text-base font-bold text-[#1d1d1f] mb-3">Descripción de la Propiedad</h3>
              <p className="text-sm text-zinc-600 leading-relaxed whitespace-pre-line font-normal">
                {property.description}
              </p>
            </div>
          </ScrollReveal>

          {/* Lead & interest management dashboard visible only to the owning agent */}
          {canManageProperty && (
            <ScrollReveal variant="up" delay={210}>
              <div className="glass-panel rounded-3xl p-6 sm:p-8 space-y-5">
                <div className="flex items-center justify-between gap-2">
                  <div>
                    <h3 className="text-base font-bold text-[#1d1d1f] flex items-center gap-2">
                      <Flame className="w-4 h-4 text-zinc-800" />
                      Leads y Niveles de Interés
                    </h3>
                    <p className="text-xs text-zinc-500 mt-0.5">
                      Calculado automáticamente según usuarios que vieron/clickearon la propiedad y solicitudes de contacto.
                    </p>
                  </div>
                </div>

                {interestSummary && (
                  <div className="grid grid-cols-3 gap-3">
                    <div className="p-3.5 rounded-2xl glass-panel-muted">
                      <span className="text-[10px] font-semibold uppercase tracking-wider text-zinc-500 flex items-center gap-1">
                        <Users className="w-3 h-3" /> Interesados
                      </span>
                      <div className="text-xl font-bold text-[#1d1d1f] mt-1">
                        {interestSummary.unique_interested_users}
                      </div>
                    </div>
                    <div className="p-3.5 rounded-2xl glass-panel-muted">
                      <span className="text-[10px] font-semibold uppercase tracking-wider text-zinc-500 flex items-center gap-1">
                        <Eye className="w-3 h-3" /> Vistas / Clics
                      </span>
                      <div className="text-xl font-bold text-[#1d1d1f] mt-1">
                        {interestSummary.total_views}
                      </div>
                    </div>
                    <div className="p-3.5 rounded-2xl glass-panel-muted">
                      <span className="text-[10px] font-semibold uppercase tracking-wider text-zinc-500 flex items-center gap-1">
                        <MessageSquare className="w-3 h-3" /> Solicitudes
                      </span>
                      <div className="text-xl font-bold text-[#1d1d1f] mt-1">
                        {interestSummary.total_contact_requests}
                      </div>
                    </div>
                  </div>
                )}

                {leads.length === 0 ? (
                  <p className="text-xs text-zinc-500 py-4 text-center border border-dashed border-zinc-300 rounded-2xl">
                    Aún no hay usuarios que hayan visto o solicitado contacto por esta propiedad.
                  </p>
                ) : (
                  <div className="space-y-3">
                    {leads.map((lead, idx) => (
                      <div
                        key={lead.lead_id}
                        style={{ animationDelay: `${Math.min(idx * 60, 300)}ms` }}
                        className="p-4 rounded-2xl bg-white/75 border border-black/[0.06] space-y-2 animate-panel-enter transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] hover:bg-white/95 hover:shadow-md hover:-translate-y-0.5"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div>
                            <div className="text-sm font-semibold text-[#1d1d1f]">
                              {lead.user_name}{' '}
                              <span className="text-[11px] font-normal text-zinc-400">
                                (ID #{lead.user_id})
                              </span>
                            </div>
                            <p className="text-[11px] text-zinc-500">{lead.source_lead}</p>
                          </div>
                          <span
                            className={`text-[11px] font-semibold px-2.5 py-1 rounded-full border ${tierStyles(
                              lead.interest_tier
                            )}`}
                          >
                            Interés {lead.interest_tier} ({Math.round(lead.interest_level)}%)
                          </span>
                        </div>

                        <div className="flex items-center gap-4 text-[11px] text-zinc-500">
                          <span className="inline-flex items-center gap-1">
                            <Eye className="w-3 h-3" /> {lead.views_count} vista(s)
                          </span>
                          <span className="inline-flex items-center gap-1">
                            <MessageSquare className="w-3 h-3" /> {lead.contact_count} solicitud(es)
                          </span>
                        </div>

                        {lead.last_message && (
                          <p className="text-xs text-zinc-700 bg-zinc-100/80 rounded-xl px-3 py-2">
                            “{lead.last_message}”
                          </p>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </ScrollReveal>
          )}
        </div>

        <aside>
          <ScrollReveal variant="up" delay={120}>
            <div className="glass-panel-dark rounded-3xl p-6 sticky top-24 text-white space-y-6">
              <div>
                <span className="text-[11px] font-semibold text-zinc-400 uppercase tracking-wider block">
                  Precio de venta
                </span>
                <div className="text-3xl sm:text-4xl font-extrabold text-white mt-1">
                  {formatPrice(property.price_cents, property.currency)}
                </div>
              </div>

              {agent ? (
                <div className="p-4 rounded-2xl bg-white/[0.08] border border-white/10 backdrop-blur-md transition-colors duration-300 hover:bg-white/[0.11]">
                  <div className="flex items-center justify-between mb-3">
                    <span className="text-xs font-semibold text-zinc-300">Agente Vendedor</span>
                    <span className="text-[10px] font-medium uppercase tracking-wider px-2 py-0.5 rounded-full bg-white/10 text-zinc-200">
                      {agent.type}
                    </span>
                  </div>
                  <div className="flex items-center gap-3">
                    <div className="w-11 h-11 rounded-2xl bg-white text-zinc-900 font-bold flex items-center justify-center text-sm shadow-sm">
                      {agentInitials}
                    </div>
                    <div>
                      <h4 className="text-sm font-semibold text-white">{agentFullName}</h4>
                      <p className="text-xs text-zinc-400">Licencia: {agent.license_number}</p>
                    </div>
                  </div>

                  <div className="mt-4 pt-4 border-t border-white/10 text-xs text-zinc-300 space-y-2">
                    {agent.phone && (
                      <div className="flex items-center gap-2">
                        <Phone className="w-3.5 h-3.5 text-zinc-400" />
                        <span>{agent.phone}</span>
                      </div>
                    )}
                    <div className="flex items-center gap-2">
                      <Mail className="w-3.5 h-3.5 text-zinc-400" />
                      <span className="truncate">{agent.email}</span>
                    </div>
                  </div>
                </div>
              ) : (
                <div className="p-4 rounded-2xl bg-white/[0.06] border border-white/10 text-xs text-zinc-400">
                  Información del agente no disponible para esta publicación.
                </div>
              )}

              {/* Only regular users see the contact / request visit box */}
              {isUser && agent && (
                contacted ? (
                  <div className="p-3.5 bg-white/15 border border-white/20 rounded-xl text-white text-xs flex items-center gap-2.5 backdrop-blur-md animate-panel-enter">
                    <CheckCircle2 className="w-4 h-4 shrink-0 text-emerald-400" />
                    <span>¡Solicitud enviada con éxito! {agentFullName} recibirá tus datos y se pondrá en contacto contigo.</span>
                  </div>
                ) : (
                  <form onSubmit={handleContactSubmit} noValidate className="space-y-3">
                    <div>
                      <label htmlFor="visit-message" className="block text-[11px] font-medium text-zinc-300 mb-1.5">
                        Mensaje para {agentFullName}
                      </label>
                      <textarea
                        id="visit-message"
                        rows={3}
                        value={contactMessage}
                        onChange={(e) => setContactMessage(e.target.value)}
                        className="w-full rounded-xl bg-white/10 border border-white/15 px-3 py-2 text-xs text-white placeholder-zinc-400 focus:outline-none focus:border-white/40 focus:bg-white/15 transition-colors resize-none"
                        placeholder="Indica horarios disponibles o consultas sobre el inmueble..."
                      />
                    </div>

                    {contactError && (
                      <p className="text-xs text-red-300 bg-red-500/15 border border-red-400/30 rounded-xl px-3 py-2">
                        {contactError}
                      </p>
                    )}

                    <button
                      type="submit"
                      disabled={contactSubmitting}
                      className="w-full py-3 px-4 rounded-xl bg-white hover:bg-zinc-100 disabled:opacity-60 text-zinc-900 font-semibold text-sm cursor-pointer transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] shadow-sm hover:shadow-lg hover:-translate-y-0.5 active:scale-[0.97] active:translate-y-0"
                    >
                      {contactSubmitting ? 'Enviando solicitud...' : 'Contactar Agente / Solicitar Visita'}
                    </button>
                  </form>
                )
              )}

              {/* Agents manage properties rather than requesting buyer visits */}
              {isAgent && (
                <div className="p-3.5 bg-white/[0.08] border border-white/15 rounded-xl text-zinc-200 text-xs flex items-center gap-2.5">
                  <Briefcase className="w-4 h-4 shrink-0 text-zinc-300" />
                  <span>
                    {canManageProperty
                      ? 'Esta propiedad pertenece a tu cartera. Revisa abajo los leads e interés de los usuarios.'
                      : 'Vista de agente: solo los usuarios compradores solicitan visitas.'}
                  </span>
                </div>
              )}
            </div>
          </ScrollReveal>
        </aside>
      </div>
    </div>
  )
}
