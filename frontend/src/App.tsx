import React from 'react'
import { BrowserRouter, Routes, Route, Navigate, Outlet } from 'react-router-dom'
import { AuthProvider, useAuth } from '@/context/AuthContext'
import { MainLayout } from '@/components/layout/MainLayout'
import { LoginPage } from '@/modules/login'
import { HomePage } from '@/pages/HomePage'
import { PropertiesPage } from '@/pages/PropertiesPage'
import { PropertyDetailPage } from '@/pages/PropertyDetailPage'
import { CreatePropertyPage } from '@/pages/CreatePropertyPage'
import { EditPropertyPage } from '@/pages/EditPropertyPage'

const RequireAuth: React.FC = () => {
  const { isAuthenticated, isLoading } = useAuth()
  if (isLoading) return null
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <Outlet />
}

const RequireAgent: React.FC = () => {
  const { isAgent, isLoading } = useAuth()
  if (isLoading) return null
  if (!isAgent) return <Navigate to="/propiedades" replace />
  return <Outlet />
}

export const App: React.FC = () => {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          {/* Entry login window */}
          <Route path="/" element={<Navigate to="/login" replace />} />
          <Route path="/login" element={<LoginPage />} />

          {/* Authenticated application routes */}
          <Route element={<RequireAuth />}>
            <Route element={<MainLayout />}>
              <Route path="/inicio" element={<HomePage />} />
              <Route path="/propiedades" element={<PropertiesPage />} />
              <Route path="/propiedades/:id" element={<PropertyDetailPage />} />

              {/* Agent-only property management routes */}
              <Route element={<RequireAgent />}>
                <Route path="/propiedades/:id/editar" element={<EditPropertyPage />} />
                <Route path="/nueva-propiedad" element={<CreatePropertyPage />} />
              </Route>
            </Route>
          </Route>

          <Route path="*" element={<Navigate to="/login" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}

export default App
