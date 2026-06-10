import { Navigate } from 'react-router-dom'
import { PropsWithChildren } from 'react'

const ProtectedRoute = ({ children }: PropsWithChildren) => {
  const token = localStorage.getItem('auth_token')
  return token ? <>{children}</> : <Navigate to="/login" replace />
}

export default ProtectedRoute
