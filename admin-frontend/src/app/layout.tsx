import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Divide AI - Admin Dashboard',
  description: 'Sistema de gerenciamento de mesas para restaurantes',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="pt-BR">
      <body>{children}</body>
    </html>
  )
}
