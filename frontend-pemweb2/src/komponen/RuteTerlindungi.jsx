import { Navigate } from 'react-router-dom'
import { ambilToken } from '../api/sesi'
import BilahAtas from './BilahAtas'

export default function RuteTerlindungi({ children }) {
  const token = ambilToken()

  if (!token) {
    return <Navigate to="/login" replace />
  }

  return (
    <>
      <BilahAtas />
      {children}
    </>
  )
}