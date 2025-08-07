import type { Metadata } from 'next'

export const metadata: Metadata = {
  title: 'Divide AI - Cliente',
  description: 'Aplicativo de pedidos para clientes do restaurante',
  viewport: 'width=device-width, initial-scale=1, maximum-scale=1',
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
